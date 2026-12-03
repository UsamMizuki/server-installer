package history

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// OpenApplication opens the shared database, importing the previous file when needed.
func OpenApplication(dataDir string) (*Repository, error) {
	path := filepath.Join(dataDir, "installer.db")
	if err := migrateDatabaseFile(filepath.Join(dataDir, "history.db"), path); err != nil {
		return nil, fmt.Errorf("迁移应用数据库：%w", err)
	}
	repo, err := Open(path)
	if err != nil {
		return nil, err
	}
	if err := repo.MigrateTemplates(filepath.Join(dataDir, "templates.json")); err != nil {
		repo.Close()
		return nil, err
	}
	return repo, nil
}

func migrateDatabaseFile(oldPath, newPath string) error {
	if _, err := os.Stat(newPath); !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if _, err := os.Stat(oldPath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	dsn, err := databaseURI(oldPath)
	if err != nil {
		return err
	}
	dsn.RawQuery = "mode=ro"
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return err
	}
	defer db.Close()

	temp, err := os.MkdirTemp(filepath.Dir(newPath), ".installer-db-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	snapshot := filepath.Join(temp, "installer.db")
	// SQLite includes committed WAL frames in the snapshot and leaves the old file in place.
	if _, err := db.Exec("VACUUM INTO ?", snapshot); err != nil {
		return err
	}
	return publishDatabase(snapshot, newPath)
}

func databaseURI(path string) (url.URL, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return url.URL{}, err
	}
	absolute = filepath.ToSlash(absolute)
	if !strings.HasPrefix(absolute, "/") {
		absolute = "/" + absolute
	}
	return url.URL{Scheme: "file", Path: absolute}, nil
}
