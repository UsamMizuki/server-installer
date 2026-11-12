package history

import (
	"bytes"
	"os"
	"path/filepath"
	"server-installer/internal/task"
	"strings"
	"testing"
	"time"
)

func TestChunkedLogFullAndPagedLegacyCompatibility(t *testing.T) {
	dir := t.TempDir()
	r, err := Open(filepath.Join(dir, "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	text := strings.Repeat("完整输出：中文 abc\n", 40000)
	path := filepath.Join(dir, "host.log")
	if err = os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	rec := task.Record{ID: "chunked", Name: "test", Start: time.Now(), End: time.Now(), Results: []task.Result{{Address: "host", State: task.Success, LogPath: path, LogBytes: int64(len(text))}}}
	if err = r.Save(rec); err != nil {
		t.Fatal(err)
	}
	full, err := r.Log(rec.ID, "host")
	if err != nil || full != text {
		t.Fatal("chunked log not complete")
	}
	for _, offset := range []int{0, 60000, 65536, 100000, len(text) - 100} {
		part, size, err := r.LogPage(rec.ID, "host", offset, 32000)
		if err != nil || size != len(text) || len(part) > 32010 {
			t.Fatalf("page %d %d %v", offset, size, err)
		}
	}
	all, err := r.ListSummary(Filter{})
	if err != nil || len(all) != 1 || all[0].Results[0].Log != "" {
		t.Fatal("summary loaded full output")
	}
	var csv bytes.Buffer
	if err = r.Export(&csv, all); err != nil || !strings.Contains(csv.String(), "完整输出") {
		t.Fatal("export omitted log")
	}
	if err = r.Delete(rec.ID); err != nil {
		t.Fatal(err)
	}
	var n int
	r.db.QueryRow("SELECT COUNT(*) FROM log_chunks").Scan(&n)
	if n != 0 {
		t.Fatal("chunks not deleted")
	}
	rec.ID = "legacy"
	rec.Results[0].LogPath = ""
	rec.Results[0].Log = "legacy output"
	if err = r.Save(rec); err != nil {
		t.Fatal(err)
	}
	part, size, err := r.LogPage("legacy", "host", 0, 100)
	if err != nil || part != "legacy output" || size != 13 {
		t.Fatal("legacy history incompatible")
	}
}
