package history

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

type Repository struct {
	db   *sql.DB
	path string
}

const schema = `
 CREATE TABLE IF NOT EXISTS install_templates (
  id INTEGER PRIMARY KEY, name TEXT NOT NULL, payload TEXT NOT NULL, archived INTEGER NOT NULL DEFAULT 0 CHECK (archived IN (0, 1))
 );
 CREATE UNIQUE INDEX IF NOT EXISTS install_templates_active_name ON install_templates(name) WHERE archived = 0;
 CREATE TABLE IF NOT EXISTS tasks (
  id TEXT PRIMARY KEY, name TEXT NOT NULL, script TEXT NOT NULL, files TEXT NOT NULL, start TEXT NOT NULL, end TEXT NOT NULL,
  template_id INTEGER REFERENCES install_templates(id)
 );
 CREATE TABLE IF NOT EXISTS results (
  task_id TEXT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE, address TEXT NOT NULL, state TEXT NOT NULL,
  start TEXT NOT NULL, end TEXT NOT NULL, exit_code INTEGER NOT NULL, error TEXT NOT NULL, PRIMARY KEY(task_id,address)
 );
 CREATE TABLE IF NOT EXISTS log_chunks (
  task_id TEXT NOT NULL, address TEXT NOT NULL, seq INTEGER NOT NULL, data BLOB NOT NULL, PRIMARY KEY(task_id,address,seq),
  FOREIGN KEY(task_id,address) REFERENCES results(task_id,address) ON DELETE CASCADE
 );
 CREATE TABLE IF NOT EXISTS install_plans (
  id INTEGER PRIMARY KEY, name TEXT NOT NULL, start_date TEXT NOT NULL, end_date TEXT NOT NULL CHECK (end_date >= start_date)
 );
 CREATE TABLE IF NOT EXISTS install_plan_targets (
  plan_id INTEGER NOT NULL REFERENCES install_plans(id) ON DELETE CASCADE,
  template_id INTEGER NOT NULL REFERENCES install_templates(id),
  target_count INTEGER NOT NULL CHECK (target_count > 0),
  PRIMARY KEY (plan_id, template_id)
 );
 CREATE INDEX IF NOT EXISTS install_plan_targets_template ON install_plan_targets(template_id);`

func Open(path string) (*Repository, error) {
	dsn, err := databaseURI(path)
	if err != nil {
		return nil, err
	}
	// All repository transactions write. Acquire the writer lock before
	// reading migration state, even when two instances open the same file.
	dsn.RawQuery = "_txlock=immediate&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)"
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		db.Close()
		return nil, err
	}
	if err := upgradeSchema(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("升级数据库结构：%w", err)
	}
	return &Repository{db: db, path: path}, nil
}
func (r *Repository) Close() error { return r.db.Close() }
