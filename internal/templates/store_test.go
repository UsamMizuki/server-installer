package templates

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTemplateLifecycle(t *testing.T) {
	file := filepath.Join(t.TempDir(), "templates.json")
	original := Template{ScriptDir: "/opt/run directory", Name: "部署", Password: "saved-password", Passphrase: "saved-passphrase", Script: "C:/安装.sh", Files: []string{"C:/包.zip"}, AttachmentDir: "/opt/packages", User: "root", Verify: true, Concurrency: 5}
	if err := Save(file, original); err != nil {
		t.Fatal(err)
	}
	all, err := List(file)
	if err != nil || len(all) != 1 || all[0].ScriptDir != original.ScriptDir || all[0].Script != original.Script || all[0].Files[0] != original.Files[0] || all[0].Password != original.Password || all[0].Passphrase != original.Passphrase {
		t.Fatalf("%+v %v", all, err)
	}
	original.Concurrency = 3
	if err = Save(file, original); err != nil {
		t.Fatal(err)
	}
	all, err = List(file)
	if err != nil || len(all) != 1 || all[0].Concurrency != 3 {
		t.Fatal("update failed")
	}
	raw, _ := os.ReadFile(file)
	for _, forbidden := range []string{"Targets"} {
		if strings.Contains(string(raw), forbidden) {
			t.Fatal("credential/target field serialized")
		}
	}
	if err = Save(file, Template{Name: " "}); err == nil {
		t.Fatal("empty name accepted")
	}
	if err = Delete(file, "部署"); err != nil {
		t.Fatal(err)
	}
	all, err = List(file)
	if err != nil || len(all) != 0 {
		t.Fatal("delete failed")
	}
}
