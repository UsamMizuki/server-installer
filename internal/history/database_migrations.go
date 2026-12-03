package history

import (
	"database/sql"
	"fmt"
)

const currentSchemaVersion = 2 // Version 1 awaits the legacy JSON import.

func upgradeSchema(db *sql.DB) error {
	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version > currentSchemaVersion {
		return fmt.Errorf("数据库版本 %d 高于程序支持的版本 %d", version, currentSchemaVersion)
	}
	if version != 0 {
		return nil
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := tx.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version != 0 {
		return tx.Commit()
	}
	if _, err := tx.Exec(schema); err != nil {
		return err
	}
	if err := mergeTemplateRuns(tx); err != nil {
		return err
	}
	if err := migrateInlineLogs(tx); err != nil {
		return err
	}
	if _, err := tx.Exec(`
		UPDATE install_templates SET payload = json_remove(CAST(payload AS TEXT), '$.Name')
		WHERE json_type(CAST(payload AS TEXT), '$.Name') IS NOT NULL;
		CREATE INDEX IF NOT EXISTS tasks_template ON tasks(template_id) WHERE template_id IS NOT NULL;
	`); err != nil {
		return err
	}
	imported, err := hasSchemaObject(tx, "table", "catalog_migrations")
	if err != nil {
		return err
	}
	if imported {
		if err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM catalog_migrations WHERE name = 'templates-json-v1')").Scan(&imported); err != nil {
			return err
		}
		if _, err := tx.Exec("DROP TABLE catalog_migrations"); err != nil {
			return err
		}
	}
	version = 1
	if imported {
		version = currentSchemaVersion
	}
	if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", version)); err != nil {
		return err
	}
	return tx.Commit()
}

func hasSchemaObject(tx *sql.Tx, kind, name string) (bool, error) {
	var exists bool
	err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM sqlite_schema WHERE type=? AND name=?)", kind, name).Scan(&exists)
	return exists, err
}

func hasColumn(tx *sql.Tx, table, column string) (bool, error) {
	var exists bool
	err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM pragma_table_info(?) WHERE name=?)", table, column).Scan(&exists)
	return exists, err
}

func mergeTemplateRuns(tx *sql.Tx) error {
	hasTemplateID, err := hasColumn(tx, "tasks", "template_id")
	if err != nil {
		return err
	}
	if !hasTemplateID {
		if _, err := tx.Exec("ALTER TABLE tasks ADD COLUMN template_id INTEGER REFERENCES install_templates(id)"); err != nil {
			return err
		}
	}
	hasRuns, err := hasSchemaObject(tx, "table", "install_template_runs")
	if err != nil || !hasRuns {
		return err
	}
	_, err = tx.Exec(`
		UPDATE tasks SET template_id = runs.template_id
		FROM install_template_runs runs WHERE tasks.id = runs.task_id;
		DROP TABLE install_template_runs;
	`)
	return err
}

func migrateInlineLogs(tx *sql.Tx) error {
	hasLog, err := hasColumn(tx, "results", "log")
	if err != nil || !hasLog {
		return err
	}
	// Keep existing nonempty chunks authoritative. Slice inline logs as bytes
	// so the migrated chunks work with the same byte offsets as newly saved logs.
	_, err = tx.Exec(`
		WITH RECURSIVE slices(result_id, seq, size) AS (
			SELECT results.rowid, 0, length(CAST(results.log AS BLOB)) FROM results
			WHERE length(CAST(results.log AS BLOB)) > 0 AND NOT EXISTS (
				SELECT 1 FROM log_chunks c WHERE c.task_id=results.task_id AND c.address=results.address AND length(c.data)>0
			)
			UNION ALL
			SELECT result_id, seq + 1, size FROM slices WHERE (seq + 1) * ? < size
		)
		INSERT OR REPLACE INTO log_chunks (task_id,address,seq,data)
		SELECT results.task_id, results.address, slices.seq,
			substr(CAST(results.log AS BLOB), slices.seq * ? + 1, ?)
		FROM slices JOIN results ON results.rowid=slices.result_id;
	`, logChunkSize, logChunkSize, logChunkSize)
	if err != nil {
		return err
	}
	_, err = tx.Exec("ALTER TABLE results DROP COLUMN log")
	return err
}
