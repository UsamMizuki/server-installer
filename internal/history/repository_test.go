package history

import (
	"bytes"
	"path/filepath"
	"server-installer/internal/task"
	"strings"
	"testing"
	"time"
)

func TestLifecycle(t *testing.T) {
	r, err := Open(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	now := time.Now()
	rec := task.Record{ID: "1", Name: "=test", Script: "安装.sh", Files: []string{"a.zip"}, Start: now, End: now.Add(time.Second), Results: []task.Result{{Address: "127.0.0.1:22", State: task.Success, Start: now, End: now.Add(time.Second), ExitCode: 0, Log: "你好\n"}, {Address: "127.0.0.2:22", State: task.Failed, Start: now, End: now, ExitCode: 2, Error: "failed"}}}
	if err = r.Save(rec); err != nil {
		t.Fatal(err)
	}
	if err = r.Save(rec); err == nil {
		t.Fatal("duplicate ID accepted")
	}
	all, err := r.List(Filter{})
	if err != nil || len(all) != 1 || len(all[0].Results) != 2 {
		t.Fatalf("%+v %v", all, err)
	}
	filtered, err := r.List(Filter{State: task.Failed})
	if err != nil || len(filtered) != 1 || len(filtered[0].Results) != 1 {
		t.Fatalf("filter: %+v %v", filtered, err)
	}
	filtered, err = r.List(Filter{From: now.Add(time.Hour)})
	if err != nil || len(filtered) != 0 {
		t.Fatal("time filter")
	}
	n, err := r.SuccessCount()
	if n != 1 || err != nil {
		t.Fatalf("count %d %v", n, err)
	}
	var csv bytes.Buffer
	if err = Export(&csv, all); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(csv.String(), "'=test") || !strings.Contains(csv.String(), "你好") {
		t.Fatal(csv.String())
	}
	if err = r.Delete("1"); err != nil {
		t.Fatal(err)
	}
	results, err := r.Results("1")
	if err != nil || len(results) != 0 {
		t.Fatal("cascade failed")
	}
}
