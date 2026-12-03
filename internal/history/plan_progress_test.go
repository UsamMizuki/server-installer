package history

import (
	"path/filepath"
	"testing"
	"time"

	"server-installer/internal/task"
	"server-installer/internal/templates"
)

func TestInstalledCountsUsesSuccessfulTemplateRunsWithinPlanDates(t *testing.T) {
	repo, err := Open(filepath.Join(t.TempDir(), "installer.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	for _, name := range []string{"a", "b"} {
		if err := repo.SaveTemplate(0, templates.Template{Name: name}); err != nil {
			t.Fatal(err)
		}
	}
	all, err := repo.Templates()
	if err != nil || len(all) != 2 {
		t.Fatalf("templates: %v, err %v", all, err)
	}
	loc := time.FixedZone("UTC+8", 8*60*60)
	start := time.Date(2026, 12, 3, 0, 0, 0, 0, loc)
	end := start.AddDate(0, 0, 2)
	result := func(address string, state task.State, finished time.Time) task.Result {
		return task.Result{Address: address, State: state, End: finished.UTC()}
	}
	save := func(id string, templateID int64, results ...task.Result) {
		t.Helper()
		record := task.Record{ID: id, TemplateID: templateID, Name: "a", Start: start.Add(-time.Hour), End: end, Results: results}
		if err := repo.Save(record); err != nil {
			t.Fatal(err)
		}
	}
	save("batch-1", all[0].ID,
		result("a:22", task.Success, start),
		result("b:22", task.Failed, start),
		result("c:22", task.Success, start.Add(-time.Nanosecond)),
		result("d:22", task.Success, end),
	)
	save("batch-2", all[0].ID,
		result("a:22", task.Success, start.Add(time.Hour)),
		result("e:22", task.Success, end.Add(-time.Nanosecond)),
	)
	save("different-template", all[1].ID, result("a:22", task.Success, start))
	save("unlinked", 0, result("f:22", task.Success, start))
	plan := InstallPlan{StartDate: "2026-12-03", EndDate: "2026-12-04",
		Targets: []InstallTarget{{TemplateID: all[0].ID}, {TemplateID: all[1].ID}}}
	counts, err := repo.InstalledCounts(plan, loc)
	if err != nil || len(counts) != 2 || counts[all[0].ID] != 2 || counts[all[1].ID] != 1 {
		t.Fatalf("unexpected counts: %v, err %v", counts, err)
	}
}
