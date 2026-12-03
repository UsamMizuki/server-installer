package ui

import (
	"fyne.io/fyne/v2/test"
	"server-installer/internal/templates"
	"testing"
)

func TestTemplateEditingAndReset(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	u := &application{templateMode: true, editingTemplateID: 1}
	u.taskPage()
	u.applyTemplate(templates.Template{Name: "old", Password: "saved-password", Passphrase: "saved-key", Script: "install.sh", ScriptDir: "/opt/app", Files: []string{"file.zip"}, User: "deploy", Concurrency: 3, MaxConcurrency: 10, ConnectSeconds: 30, ExecuteSeconds: 60})
	if u.scriptDir.Text != "/opt/app" {
		t.Fatal("script directory not restored")
	}
	if u.password.Text != "saved-password" || u.passphrase.Text != "saved-key" {
		t.Fatal("saved credentials not restored")
	}
	u.resetTemplateForm()
	if u.scriptDir.Text != "" || u.script.Text != "" || u.password.Text != "" || len(u.attachments) != 0 || u.editingTemplateID != 0 || u.name.Text == "old" || u.editorTabs.SelectedIndex() != 0 {
		t.Fatal("creation form retains saved template")
	}
}
