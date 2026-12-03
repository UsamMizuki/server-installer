package history

import (
	"os"
	"path/filepath"
	"testing"

	"server-installer/internal/templates"
)

func TestOpenApplicationMigratesPreviousDatabase(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "测试 #data")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	oldPath := filepath.Join(dir, "history.db")
	old, err := Open(oldPath)
	if err != nil {
		t.Fatal(err)
	}
	defer old.Close()
	// Leave the old connection open so its committed writes remain in the WAL.
	if err := old.SaveTemplate(0, templates.Template{Name: "旧模板"}); err != nil {
		t.Fatal(err)
	}
	all, err := old.Templates()
	if err != nil || len(all) != 1 {
		t.Fatalf("load old templates: count %d, err %v", len(all), err)
	}
	plan := InstallPlan{Name: "旧计划", StartDate: "2026-12-03", EndDate: "2026-12-05", Targets: []InstallTarget{{TemplateID: all[0].ID, Count: 20}}}
	if err := old.CreateInstallPlan(plan); err != nil {
		t.Fatal(err)
	}
	if err := old.MigrateTemplates(filepath.Join(dir, "templates.json")); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(oldPath + "-wal"); err != nil || info.Size() == 0 {
		t.Fatalf("expected a populated legacy WAL, err %v", err)
	}
	next, err := OpenApplication(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer next.Close()
	if _, err := os.Stat(filepath.Join(dir, "installer.db")); err != nil {
		t.Fatal(err)
	}
	plans, err := next.InstallPlans()
	if err != nil || len(plans) != 1 || plans[0].Name != plan.Name || plans[0].Targets[0].Count != 20 {
		t.Fatalf("legacy plan missing: %+v, err %v", plans, err)
	}
	if err := next.DeleteInstallPlan(plans[0].ID); err != nil {
		t.Fatal(err)
	}
	reopened, err := OpenApplication(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	plans, err = reopened.InstallPlans()
	if err != nil || len(plans) != 0 {
		t.Fatalf("old file overwrote the new database: %+v, err %v", plans, err)
	}
	plans, err = old.InstallPlans()
	if err != nil || len(plans) != 1 {
		t.Fatalf("old database changed: %+v, err %v", plans, err)
	}
}
