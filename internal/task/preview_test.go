package task

import (
	"context"
	"io"
	"server-installer/internal/config"
	"strings"
	"testing"
	"time"
)

type verboseExecutor struct{ started, release chan struct{} }

func (e verboseExecutor) Execute(ctx context.Context, j config.Job, target config.Target, update func(Result), out, stderr io.Writer) (int, error) {
	text := strings.Repeat("large stdout 中文\n", 100000)
	if _, err := io.WriteString(out, text); err != nil {
		return -1, err
	}
	close(e.started)
	select {
	case <-e.release:
		return 0, nil
	case <-ctx.Done():
		return -1, ctx.Err()
	}
}
func TestLargeOutputUsesBoundedPreviewAndMetadata(t *testing.T) {
	var m Manager
	defer m.ClearSpools()
	defer m.Cancel()
	j := testJob(t)
	j.Targets = j.Targets[:1]
	j.Targets[0].Auth = config.Auth{}
	e := verboseExecutor{make(chan struct{}), make(chan struct{})}
	if err := m.Start(j, e, nil); err != nil {
		t.Fatal(err)
	}
	select {
	case <-e.started:
	case <-time.After(5 * time.Second):
		t.Fatal("writer blocked")
	}
	meta := m.StatusSnapshot()[0]
	if meta.Log != "" || meta.LogBytes < 1000000 {
		t.Fatal("metadata contains log or misses bytes")
	}
	preview, version := m.Preview(0, -1)
	if len(preview) > 24*1024 || strings.Count(strings.TrimSuffix(preview, "\n"), "\n") >= 200 || version != meta.LogBytes {
		t.Fatal("preview not bounded")
	}
	same, v := m.Preview(0, version)
	if same != "" || v != version {
		t.Fatal("unchanged preview reallocated")
	}
	if len(m.Snapshot()[0].Log) > 64*1024 {
		t.Fatal("live snapshot unbounded")
	}
	close(e.release)
	wait(t, &m)
}
