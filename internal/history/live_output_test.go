package history

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"server-installer/internal/config"
	"server-installer/internal/task"
	"strings"
	"testing"
	"time"
)

type streamingExecutor struct{ started, release chan struct{} }

func (e streamingExecutor) Execute(ctx context.Context, j config.Job, t config.Target, update func(task.Result), out, stderr io.Writer) (int, error) {
	update(task.Result{State: task.Running})
	io.WriteString(out, "first stdout\n")
	io.WriteString(stderr, "first stderr\n")
	close(e.started)
	select {
	case <-e.release:
	case <-ctx.Done():
		return -1, ctx.Err()
	}
	io.WriteString(out, "final stdout\n")
	return 0, nil
}
func TestLiveOutputAndHistoryPersistence(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "history.db")
	repo, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	script := filepath.Join(dir, "test.sh")
	if err = os.WriteFile(script, []byte("echo test\n"), 0600); err != nil {
		t.Fatal(err)
	}
	e := streamingExecutor{make(chan struct{}), make(chan struct{})}
	var m task.Manager
	defer m.Cancel()
	saved := make(chan error, 1)
	if err = m.Start(config.Job{Name: "stream", Script: script, Targets: []config.Target{{Address: "127.0.0.1:22"}}, Concurrency: 1, MaxConcurrency: 1, ConnectTimeout: time.Second, ExecuteTimeout: time.Second}, e, func(r task.Record) { saved <- repo.Save(r) }); err != nil {
		t.Fatal(err)
	}
	select {
	case <-e.started:
	case <-time.After(2 * time.Second):
		t.Fatal("no output")
	}
	live := m.Snapshot()[0]
	if live.Terminal() || !strings.Contains(live.Log, "first stdout") || !strings.Contains(live.Log, "first stderr") {
		t.Fatalf("not visible while running: %+v", live)
	}
	close(e.release)
	select {
	case err = <-saved:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("history not saved")
	}
	<-m.Done()
	if err = repo.Close(); err != nil {
		t.Fatal(err)
	}
	repo, err = Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	all, err := repo.List(Filter{})
	if err != nil || len(all) != 1 || !strings.Contains(all[0].Results[0].Log, "final stdout") || !strings.Contains(all[0].Results[0].Log, "first stderr") {
		t.Fatalf("output not persisted: %+v %v", all, err)
	}
}
