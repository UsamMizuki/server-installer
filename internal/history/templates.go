package history

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"server-installer/internal/templates"
)

// MigrateTemplates imports the legacy catalog once, even if the catalog is later emptied.
func (r *Repository) MigrateTemplates(legacyPath string) error {
	var version int
	if err := r.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version == currentSchemaVersion {
		return nil
	}
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := tx.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version == currentSchemaVersion {
		return tx.Commit()
	}
	all, err := templates.List(legacyPath)
	if err != nil {
		return fmt.Errorf("读取旧安装模板：%w", err)
	}
	for _, t := range all {
		payload, err := templatePayload(t)
		if err != nil {
			return err
		}
		if _, err := tx.Exec("INSERT INTO install_templates (name, payload) VALUES (?, ?)", t.Name, payload); err != nil {
			return fmt.Errorf("导入模板 %q：%w", t.Name, err)
		}
	}
	if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", currentSchemaVersion)); err != nil {
		return err
	}
	return tx.Commit()
}

func templatePayload(t templates.Template) (string, error) {
	// Shadow the legacy JSON name field. The catalog column owns the name.
	payload, err := json.Marshal(struct {
		templates.Template
		Name string `json:"Name,omitempty"`
	}{Template: t})
	return string(payload), err
}

func (r *Repository) Templates() ([]templates.Template, error) {
	rows, err := r.db.Query("SELECT id, name, payload FROM install_templates WHERE archived = 0 ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var all []templates.Template
	for rows.Next() {
		var id int64
		var name string
		var payload []byte
		if err := rows.Scan(&id, &name, &payload); err != nil {
			return nil, err
		}
		var t templates.Template
		if err := json.Unmarshal(payload, &t); err != nil {
			return nil, err
		}
		t.ID, t.Name = id, name
		all = append(all, t)
	}
	return all, rows.Err()
}

func (r *Repository) SaveTemplate(id int64, t templates.Template) error {
	t.Name = strings.TrimSpace(t.Name)
	if t.Name == "" {
		return errors.New("模板名称不能为空")
	}
	payload, err := templatePayload(t)
	if err != nil {
		return err
	}
	if id == 0 {
		result, err := r.db.Exec("INSERT OR IGNORE INTO install_templates (name, payload) VALUES (?, ?)", t.Name, payload)
		return requireTemplateChange(result, err, "已存在同名模板，请刷新列表")
	}
	result, err := r.db.Exec("UPDATE OR IGNORE install_templates SET name = ?, payload = ? WHERE id = ? AND archived = 0", t.Name, payload, id)
	return requireTemplateChange(result, err, "模板已不存在或名称重复，请刷新列表")
}

func (r *Repository) DeleteTemplate(id int64) error {
	// Existing plans keep their template reference. Clear unneeded saved settings.
	result, err := r.db.Exec("UPDATE install_templates SET archived = 1, payload = '{}' WHERE id = ? AND archived = 0", id)
	return requireTemplateChange(result, err, "模板已不存在，请刷新列表")
}

func requireTemplateChange(result sql.Result, err error, message string) error {
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return errors.New(message)
	}
	return nil
}
