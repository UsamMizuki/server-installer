package task

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"server-installer/internal/config"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type testExecutor struct {
	active, peak atomic.Int32
	hold         bool
}

func (e *testExecutor) Execute(ctx context.Context, j config.Job, target config.Target, update func(Result), out, stderr io.Writer) (int, error) {
	n := e.active.Add(1)
	defer e.active.Add(-1)
	for old := e.peak.Load(); n > old; old = e.peak.Load() {
		if e.peak.CompareAndSwap(old, n) {
			break
		}
	}
	update(Result{State: Running})
	fmt.Fprint(out, "sec")
	fmt.Fprint(out, "ret")
	fmt.Fprint(stderr, "stderr\n")
	if e.hold {
		<-ctx.Done()
		return -1, ctx.Err()
	}
	select {
	case <-ctx.Done():
		return -1, ctx.Err()
	case <-time.After(20 * time.Millisecond):
	}
	if target.Address == "127.0.0.2:22" {
		panic("secret")
	}
	if target.Address == "127.0.0.3:22" {
		return 7, errors.New("failure secret")
	}
	return 0, nil
}
func testJob(t *testing.T) config.Job {
	t.Helper()
	p := filepath.Join(t.TempDir(), "install.sh")
	if err := os.WriteFile(p, []byte("echo ok\n"), 0600); err != nil {
		t.Fatal(err)
	}
	j := config.Job{Script: p, RemoteBase: "/tmp", Concurrency: 2, MaxConcurrency: 8, ConnectTimeout: time.Second, ExecuteTimeout: time.Second}
	for i := 1; i <= 10; i++ {
		j.Targets = append(j.Targets, config.Target{Address: fmt.Sprintf("127.0.0.%d:22", i), Auth: config.Auth{Password: "secret"}})
	}
	return j
}
func wait(t *testing.T, m *Manager) {
	t.Helper()
	select {
	case <-m.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("manager did not exit")
	}
}
func TestWorkerPoolIsolation(t *testing.T) {
	var m Manager
	e := &testExecutor{}
	j := testJob(t)
	if err := m.Start(j, e, nil); err != nil {
		t.Fatal(err)
	}
	wait(t, &m)
	if e.peak.Load() > 2 || e.peak.Load() < 2 {
		t.Fatalf("peak %d", e.peak.Load())
	}
	failed, success := 0, 0
	for _, r := range m.Snapshot() {
		if r.State == Failed {
			failed++
		}
		if r.State == Success {
			success++
		}
		if strings.Contains(r.Log, "secret") || strings.Contains(r.Error, "secret") {
			t.Fatal("credential leaked")
		}
		if !strings.Contains(r.Log, "[已隐藏]") {
			t.Fatal("missing redacted output")
		}
	}
	if failed != 2 || success != 8 {
		t.Fatalf("failed %d success %d", failed, success)
	}
}
func TestCancelWaitingAndRunning(t *testing.T) {
	var m Manager
	j := testJob(t)
	e := &testExecutor{hold: true}
	if err := m.Start(j, e, nil); err != nil {
		t.Fatal(err)
	}
	m.CancelTarget(j.Targets[9].Address)
	m.Cancel()
	wait(t, &m)
	for _, r := range m.Snapshot() {
		if r.State != Canceled {
			t.Fatalf("%+v", r)
		}
	}
	if err := m.Start(testJob(t), &testExecutor{}, nil); err != nil {
		t.Fatal(err)
	}
	wait(t, &m)
}
func TestRedactionChunkBoundaries(t *testing.T) {
	for _, secret := range []string{"a", "aa", "abcab", "中文口令"} {
		for split := 0; split <= len(secret); split++ {
			m := &Manager{results: make([]Result, 1)}
			w := &logWriter{m: m, auth: config.Auth{Password: secret}}
			w.Write([]byte("<<" + secret[:split]))
			w.Write([]byte(secret[split:] + ">>"))
			w.Flush()
			if got := m.results[0].Log; got != "<<[已隐藏]>>" {
				t.Fatalf("%q split %d: %q", secret, split, got)
			}
		}
	}
}

func TestCancelOneDoesNotCancelOther(t *testing.T) {
	var m Manager
	j := testJob(t)
	j.Targets = j.Targets[:2]
	e := &testExecutor{hold: true}
	if err := m.Start(j, e, nil); err != nil {
		t.Fatal(err)
	}
	defer m.Cancel()
	deadline := time.Now().Add(time.Second)
	for e.active.Load() != 2 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if e.active.Load() != 2 {
		t.Fatal("workers did not start")
	}
	m.CancelTarget(j.Targets[0].Address)
	deadline = time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		r := m.Snapshot()
		if r[0].State == Canceled {
			if r[1].Terminal() {
				t.Fatalf("other server canceled: %+v", r)
			}
			m.Cancel()
			wait(t, &m)
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("single cancel not observed")
}
