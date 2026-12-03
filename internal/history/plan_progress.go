package history

import (
	"encoding/json"
	"fmt"
	"time"

	"server-installer/internal/task"
)

// InstalledCounts counts distinct successful addresses per template in the
// plan's inclusive local date range, using each server's completion time.
func (r *Repository) InstalledCounts(plan InstallPlan, loc *time.Location) (map[int64]int64, error) {
	start, err := time.ParseInLocation(time.DateOnly, plan.StartDate, loc)
	if err != nil {
		return nil, err
	}
	end, err := time.ParseInLocation(time.DateOnly, plan.EndDate, loc)
	if err != nil {
		return nil, err
	}
	end = end.AddDate(0, 0, 1)
	ids := make([]int64, 0, len(plan.Targets))
	for _, target := range plan.Targets {
		ids = append(ids, target.TemplateID)
	}
	selected, err := json.Marshal(ids)
	if err != nil {
		return nil, err
	}
	rows, err := r.db.Query(`
		SELECT tasks.template_id, results.address, results.end
		FROM tasks
		JOIN results ON results.task_id = tasks.id
		WHERE tasks.template_id IN (SELECT value FROM json_each(?)) AND results.state = ?
	`, string(selected), string(task.Success))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type installation struct {
		templateID int64
		address    string
	}
	seen := make(map[installation]bool)
	counts := make(map[int64]int64)
	for rows.Next() {
		var installed installation
		var timestamp string
		if err := rows.Scan(&installed.templateID, &installed.address, &timestamp); err != nil {
			return nil, err
		}
		finished, err := time.Parse(layout, timestamp)
		if err != nil {
			return nil, fmt.Errorf("读取安装完成时间：%w", err)
		}
		if !finished.Before(start) && finished.Before(end) && !seen[installed] {
			seen[installed] = true
			counts[installed.templateID]++
		}
	}
	return counts, rows.Err()
}
