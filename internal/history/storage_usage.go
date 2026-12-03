package history

import (
	"errors"
	"fmt"
	"os"
)

type StorageUsage struct {
	DatabaseBytes, ExecutionLogBytes int64
}

func (r *Repository) StorageUsage() (StorageUsage, error) {
	var usage StorageUsage
	if err := r.db.QueryRow("SELECT COALESCE(SUM(length(data)),0) FROM log_chunks").Scan(&usage.ExecutionLogBytes); err != nil {
		return StorageUsage{}, fmt.Errorf("读取执行日志大小：%w", err)
	}
	for _, suffix := range []string{"", "-wal", "-shm"} {
		info, err := os.Stat(r.path + suffix)
		if suffix != "" && errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return StorageUsage{}, fmt.Errorf("读取数据库文件大小：%w", err)
		}
		usage.DatabaseBytes += info.Size()
	}
	return usage, nil
}
