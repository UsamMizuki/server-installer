package task

import (
	"context"
	"io"
	"server-installer/internal/config"
	"testing"
)

type progressExecutor struct{ ready, release chan struct{} }

func (e progressExecutor) Execute(ctx context.Context, j config.Job, target config.Target, update func(Result), out, stderr io.Writer) (int, error) {
	update(Result{State: Uploading, Uploads: []UploadProgress{{Name: "a.zip", Done: 5, Total: 10}, {Name: "b.zip", Done: 0, Total: 20}}})
	close(e.ready)
	select {
	case <-e.release:
	case <-ctx.Done():
		return -1, ctx.Err()
	}
	update(Result{Uploads: []UploadProgress{{Name: "b.zip", Done: 20, Total: 20, Complete: true}}})
	return 0, nil
}
func TestUploadProgressSnapshotIsolation(t *testing.T) {
	j := testJob(t)
	j.Targets = j.Targets[:1]
	e := progressExecutor{make(chan struct{}), make(chan struct{})}
	var m Manager
	defer m.Cancel()
	if err := m.Start(j, e, nil); err != nil {
		t.Fatal(err)
	}
	<-e.ready
	snapshot := m.Snapshot()
	if len(snapshot[0].Uploads) != 2 {
		t.Fatal("missing file progress")
	}
	snapshot[0].Uploads[0].Done = 999
	if m.Snapshot()[0].Uploads[0].Done != 5 {
		t.Fatal("snapshot mutates shared state")
	}
	close(e.release)
	wait(t, &m)
	files := m.Snapshot()[0].Uploads
	if len(files) != 2 || files[0].Done != 5 || !files[1].Complete || files[1].Done != 20 {
		t.Fatalf("progress overwritten: %+v", files)
	}
}
