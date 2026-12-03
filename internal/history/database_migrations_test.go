package history

import (
	"bytes"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
)

func TestUpgradeSchemaPreservesTemplateRunsAndLogs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "installer.db")
	legacy, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer legacy.Close()
	_, err = legacy.Exec(`
		CREATE TABLE tasks (id TEXT PRIMARY KEY,name TEXT NOT NULL,script TEXT NOT NULL,files TEXT NOT NULL,start TEXT NOT NULL,end TEXT NOT NULL);
		CREATE TABLE results (task_id TEXT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,address TEXT NOT NULL,state TEXT NOT NULL,start TEXT NOT NULL,end TEXT NOT NULL,exit_code INTEGER NOT NULL,error TEXT NOT NULL,log TEXT NOT NULL,PRIMARY KEY(task_id,address));
		CREATE TABLE log_chunks (task_id TEXT NOT NULL,address TEXT NOT NULL,seq INTEGER NOT NULL,data BLOB NOT NULL,PRIMARY KEY(task_id,address,seq),FOREIGN KEY(task_id,address) REFERENCES results(task_id,address) ON DELETE CASCADE);
		CREATE TABLE install_templates (id INTEGER PRIMARY KEY,name TEXT NOT NULL,payload TEXT NOT NULL,archived INTEGER NOT NULL DEFAULT 0);
		CREATE TABLE install_template_runs (task_id TEXT PRIMARY KEY REFERENCES tasks(id),template_id INTEGER NOT NULL REFERENCES install_templates(id));
		CREATE TABLE catalog_migrations (name TEXT PRIMARY KEY);
		INSERT INTO catalog_migrations VALUES ('templates-json-v1');
		INSERT INTO install_templates VALUES (7,'签名服务器',CAST('{"Name":"签名服务器","Script":"dss.sh"}' AS BLOB),0);
		INSERT INTO tasks VALUES ('linked','签名服务器','dss.sh','[]','2026-12-03T00:00:00Z','2026-12-03T00:00:01Z');
		INSERT INTO tasks VALUES ('custom','自定义安装','test.sh','[]','2026-12-03T00:00:00Z','2026-12-03T00:00:01Z');
		INSERT INTO install_template_runs VALUES ('linked',7);
		INSERT INTO results VALUES ('linked','host-a','成功','','',0,'','');
		INSERT INTO results VALUES ('linked','host-b','成功','','',0,'','old fallback');
		INSERT INTO results VALUES ('custom','host-c','成功','','',0,'','');
		INSERT INTO log_chunks VALUES ('linked','host-b',0,X'6368756E6B');
	`)
	if err != nil {
		t.Fatal(err)
	}
	log := strings.Repeat("a", logChunkSize-2) + "输出" + strings.Repeat("b", logChunkSize)
	if _, err := legacy.Exec("UPDATE results SET log=? WHERE address='host-a'", log); err != nil {
		t.Fatal(err)
	}
	if err := legacy.Close(); err != nil {
		t.Fatal(err)
	}
	repo, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	var tableCount int
	if err := repo.db.QueryRow("SELECT count(*) FROM sqlite_schema WHERE type='table'").Scan(&tableCount); err != nil || tableCount != 6 {
		t.Fatalf("tables=%d, err=%v", tableCount, err)
	}
	var payload string
	if err := repo.db.QueryRow("SELECT payload FROM install_templates WHERE id=7").Scan(&payload); err != nil || payload != `{"Script":"dss.sh"}` {
		t.Fatalf("template payload=%s, err=%v", payload, err)
	}
	records, err := repo.ListSummary(Filter{})
	if err != nil || len(records) != 2 {
		t.Fatalf("records=%+v, err=%v", records, err)
	}
	want := map[string]int64{"linked": 7, "custom": 0}
	for _, record := range records {
		if record.TemplateID != want[record.ID] {
			t.Fatalf("task %s template ID = %d", record.ID, record.TemplateID)
		}
	}
	for _, tc := range []struct{ taskID, address, text string }{
		{"linked", "host-a", log},
		{"linked", "host-b", "chunk"},
		{"custom", "host-c", ""},
	} {
		got, err := repo.Log(tc.taskID, tc.address)
		if err != nil || got != tc.text {
			t.Fatalf("log for %s: length=%d, err=%v", tc.address, len(got), err)
		}
	}
	offset := logChunkSize - 3
	page, size, err := repo.LogPage("linked", "host-a", offset, 10)
	if err != nil || size != len(log) || page != log[offset:offset+10] {
		t.Fatalf("log page=%q, size=%d, err=%v", page, size, err)
	}
	var csv bytes.Buffer
	if err := repo.Export(&csv, records); err != nil || !strings.Contains(csv.String(), "输出") {
		t.Fatalf("export lost historical log, err=%v", err)
	}
}
