package history

import (
	"os"
	"path/filepath"
	"testing"

	"server-installer/internal/task"
)

func TestStorageUsageCountsDatabaseFilesAndLogPayloads(t *testing.T) {
	path := filepath.Join(t.TempDir(), "installer.db")
	repo, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	record := task.Record{ID: "stored", Results: []task.Result{{Address: "host", Log: "安装成功\n"}}}
	if err := repo.Save(record); err != nil {
		t.Fatal(err)
	}
	usage, err := repo.StorageUsage()
	if err != nil {
		t.Fatal(err)
	}
	var total int64
	for _, suffix := range []string{"", "-wal", "-shm"} {
		stat, err := os.Stat(path + suffix)
		if err != nil {
			t.Fatal(err)
		}
		total += stat.Size()
	}
	if usage.DatabaseBytes != total || usage.ExecutionLogBytes != int64(len(record.Results[0].Log)) {
		t.Fatalf("storage usage = %+v, expected total %d", usage, total)
	}
	if err := repo.Delete(record.ID); err != nil {
		t.Fatal(err)
	}
	usage, err = repo.StorageUsage()
	if err != nil || usage.ExecutionLogBytes != 0 {
		t.Fatalf("deleted log is still counted: %+v, err=%v", usage, err)
	}
}
