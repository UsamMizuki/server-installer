package templates

import (
	"path/filepath"
	"testing"
)

func TestRenameAndCredentials(t *testing.T) {
	file := filepath.Join(t.TempDir(), "templates.json")
	if err := Save(file, Template{Name: "old", Password: "first"}); err != nil {
		t.Fatal(err)
	}
	if err := Replace(file, "old", Template{Name: "new", Password: "updated", Passphrase: "key-pass"}); err != nil {
		t.Fatal(err)
	}
	all, err := List(file)
	if err != nil || len(all) != 1 || all[0].Name != "new" || all[0].Password != "updated" || all[0].Passphrase != "key-pass" {
		t.Fatalf("%+v %v", all, err)
	}
	Save(file, Template{Name: "other"})
	if err = Replace(file, "new", Template{Name: "other"}); err == nil {
		t.Fatal("rename overwrote another template")
	}
	if err = Replace(file, "missing", Template{Name: "x"}); err == nil {
		t.Fatal("missing template updated")
	}
}
