package history

import (
	"database/sql"
	_ "modernc.org/sqlite"
)

type Repository struct{ db *sql.DB }

func Open(path string) (*Repository, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`PRAGMA journal_mode=WAL; PRAGMA busy_timeout=5000;
 CREATE TABLE IF NOT EXISTS tasks (id TEXT PRIMARY KEY,name TEXT NOT NULL,script TEXT NOT NULL,files TEXT NOT NULL,start TEXT NOT NULL,end TEXT NOT NULL);
 CREATE TABLE IF NOT EXISTS results (task_id TEXT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,address TEXT NOT NULL,state TEXT NOT NULL,start TEXT NOT NULL,end TEXT NOT NULL,exit_code INTEGER NOT NULL,error TEXT NOT NULL,log TEXT NOT NULL,PRIMARY KEY(task_id,address));
 CREATE TABLE IF NOT EXISTS log_chunks(task_id TEXT NOT NULL,address TEXT NOT NULL,seq INTEGER NOT NULL,data BLOB NOT NULL,PRIMARY KEY(task_id,address,seq),FOREIGN KEY(task_id,address) REFERENCES results(task_id,address) ON DELETE CASCADE);
 PRAGMA foreign_keys=ON;`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Repository{db}, nil
}
func (r *Repository) Close() error { return r.db.Close() }
