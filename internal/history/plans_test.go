package history

import (
	"path/filepath"
	"testing"

	"server-installer/internal/templates"
)

func TestTemplateMigrationAndInstallPlans(t *testing.T) {
	dir := t.TempDir()
	legacy := filepath.Join(dir, "templates.json")
	if err := templates.Save(legacy, templates.Template{Name: "签名服务器", Script: "sign.sh", ScriptDir: "/opt/install", Password: "test-password"}); err != nil {
		t.Fatal(err)
	}
	if err := templates.Save(legacy, templates.Template{Name: "部署服务器"}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "history.db")
	repo, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { repo.Close() }()
	if err := repo.MigrateTemplates(legacy); err != nil {
		t.Fatal(err)
	}
	all, err := repo.Templates()
	if err != nil || len(all) != 2 {
		t.Fatalf("load migrated templates: count %d, err %v", len(all), err)
	}
	signing, deploy := all[0], all[1]
	if signing.Name != "签名服务器" || signing.Script != "sign.sh" || signing.ScriptDir != "/opt/install" || signing.Password != "test-password" {
		t.Fatal("migration lost template settings")
	}
	first := InstallTarget{TemplateID: signing.ID, Count: 20}
	second := InstallTarget{TemplateID: deploy.ID, Count: 5}
	plan := InstallPlan{Name: "首批安装", StartDate: "2026-12-03", EndDate: "2026-12-10", Targets: []InstallTarget{first, second}}
	for _, invalid := range []InstallPlan{
		{Name: plan.Name, StartDate: plan.EndDate, EndDate: plan.StartDate, Targets: plan.Targets},
		{Name: plan.Name, StartDate: plan.StartDate, EndDate: plan.EndDate},
		{Name: plan.Name, StartDate: plan.StartDate, EndDate: plan.EndDate, Targets: []InstallTarget{first, first}},
		{Name: plan.Name, StartDate: plan.StartDate, EndDate: plan.EndDate, Targets: []InstallTarget{first, {TemplateID: deploy.ID + 100, Count: 5}}},
		{Name: plan.Name, StartDate: plan.StartDate, EndDate: plan.EndDate, Targets: []InstallTarget{{TemplateID: deploy.ID, Count: 0}}},
	} {
		if err := repo.CreateInstallPlan(invalid); err == nil {
			t.Fatalf("accepted invalid plan: %+v", invalid)
		}
	}
	var count int
	if err := repo.db.QueryRow("SELECT COUNT(*) FROM install_plans").Scan(&count); err != nil || count != 0 {
		t.Fatalf("partial plan persisted: count %d, err %v", count, err)
	}
	if err := repo.CreateInstallPlan(plan); err != nil {
		t.Fatal(err)
	}

	signing.Name = "新签名服务器"
	if err := repo.SaveTemplate(signing.ID, signing); err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteTemplate(deploy.ID); err != nil {
		t.Fatal(err)
	}
	if err := repo.Close(); err != nil {
		t.Fatal(err)
	}
	repo, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.MigrateTemplates(legacy); err != nil {
		t.Fatal(err)
	}
	all, err = repo.Templates()
	if err != nil || len(all) != 1 || all[0].Name != signing.Name || all[0].ID != signing.ID {
		t.Fatalf("legacy import ran again or template identity changed: count %d, err %v", len(all), err)
	}
	plans, err := repo.InstallPlans()
	if err != nil || len(plans) != 1 || len(plans[0].Targets) != 2 {
		t.Fatalf("read saved plan: %+v, err %v", plans, err)
	}
	if plans[0].Name != plan.Name || plans[0].StartDate != plan.StartDate || plans[0].EndDate != plan.EndDate {
		t.Fatalf("plan fields changed: %+v", plans[0])
	}
	want := map[int64]InstallTarget{
		signing.ID: {TemplateID: signing.ID, TemplateName: signing.Name, Count: 20},
		deploy.ID:  {TemplateID: deploy.ID, TemplateName: deploy.Name, Count: 5, Archived: true},
	}
	for _, target := range plans[0].Targets {
		if target != want[target.TemplateID] {
			t.Fatalf("unexpected saved target: %+v", target)
		}
	}

	edited := plans[0]
	edited.Name, edited.EndDate = "调整后的安装", "2026-12-15"
	edited.Targets = []InstallTarget{{TemplateID: deploy.ID, Count: 12}}
	invalid := edited
	invalid.Name = "不应保存的名称"
	invalid.Targets = append([]InstallTarget{{TemplateID: deploy.ID + 100, Count: 1}}, edited.Targets...)
	if err := repo.UpdateInstallPlan(invalid); err == nil {
		t.Fatal("updated plan with a missing template")
	}
	plans, err = repo.InstallPlans()
	if err != nil || len(plans) != 1 || plans[0].Name != plan.Name || len(plans[0].Targets) != 2 {
		t.Fatalf("failed edit changed plan: %+v, err %v", plans, err)
	}
	if err := repo.UpdateInstallPlan(edited); err != nil {
		t.Fatal(err)
	}
	plans, err = repo.InstallPlans()
	if err != nil || len(plans) != 1 || plans[0].Name != edited.Name || plans[0].EndDate != edited.EndDate ||
		len(plans[0].Targets) != 1 || plans[0].Targets[0].TemplateID != deploy.ID || plans[0].Targets[0].Count != 12 {
		t.Fatalf("edit did not persist: %+v, err %v", plans, err)
	}
	if err := repo.DeleteInstallPlan(edited.ID); err != nil {
		t.Fatal(err)
	}
	if err := repo.db.QueryRow("SELECT COUNT(*) FROM install_plan_targets").Scan(&count); err != nil || count != 0 {
		t.Fatalf("deleted plan left targets behind: count %d, err %v", count, err)
	}
	if err := repo.UpdateInstallPlan(edited); err == nil {
		t.Fatal("updated a deleted plan")
	}
}
