package history

import (
	"encoding/json"
	"errors"
	"strings"
	"time"
)

type InstallTarget struct {
	TemplateID   int64
	TemplateName string
	Count        int64
	Archived     bool
}

type InstallPlan struct {
	ID                       int64
	Name, StartDate, EndDate string
	Targets                  []InstallTarget
}

func (r *Repository) CreateInstallPlan(plan InstallPlan) error {
	plan.ID = 0
	return r.saveInstallPlan(plan)
}

func (r *Repository) UpdateInstallPlan(plan InstallPlan) error {
	if plan.ID <= 0 {
		return errors.New("安装计划不存在")
	}
	return r.saveInstallPlan(plan)
}

func (r *Repository) DeleteInstallPlan(id int64) error {
	result, err := r.db.Exec("DELETE FROM install_plans WHERE id = ?", id)
	return requireTemplateChange(result, err, "安装计划已不存在")
}

func (r *Repository) saveInstallPlan(plan InstallPlan) error {
	name := strings.TrimSpace(plan.Name)
	if name == "" {
		return errors.New("请输入计划名称")
	}
	start, err := time.Parse(time.DateOnly, plan.StartDate)
	if err != nil || start.Year() < 1 {
		return errors.New("请输入有效的开始日期（YYYY-MM-DD）")
	}
	end, err := time.Parse(time.DateOnly, plan.EndDate)
	if err != nil || end.Year() < 1 {
		return errors.New("请输入有效的结束日期（YYYY-MM-DD）")
	}
	if end.Before(start) {
		return errors.New("结束日期不能早于开始日期")
	}
	if len(plan.Targets) == 0 {
		return errors.New("请选择至少一个安装模板")
	}
	seen := make(map[int64]bool, len(plan.Targets))
	for _, target := range plan.Targets {
		if seen[target.TemplateID] {
			return errors.New("同一计划中每个模板只能添加一次")
		}
		seen[target.TemplateID] = true
		if target.Count <= 0 {
			return errors.New("目标台数必须为正整数")
		}
	}
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	id := plan.ID
	if id == 0 {
		result, err := tx.Exec("INSERT INTO install_plans (name, start_date, end_date) VALUES (?, ?, ?)", name, plan.StartDate, plan.EndDate)
		if err != nil {
			return err
		}
		id, err = result.LastInsertId()
		if err != nil {
			return err
		}
	} else {
		result, err := tx.Exec("UPDATE install_plans SET name = ?, start_date = ?, end_date = ? WHERE id = ?", name, plan.StartDate, plan.EndDate, id)
		if err := requireTemplateChange(result, err, "安装计划已不存在"); err != nil {
			return err
		}
	}
	for _, target := range plan.Targets {
		result, err := tx.Exec(`
			INSERT INTO install_plan_targets (plan_id, template_id, target_count)
			SELECT ?, id, ? FROM install_templates WHERE id = ? AND
			  (archived = 0 OR EXISTS (
			    SELECT 1 FROM install_plan_targets WHERE plan_id = ? AND template_id = install_templates.id
			  ))
			ON CONFLICT(plan_id, template_id) DO UPDATE SET target_count = excluded.target_count
		`, id, target.Count, target.TemplateID, id)
		if err := requireTemplateChange(result, err, "所选模板已不存在，请重新打开表单"); err != nil {
			return err
		}
	}
	if plan.ID != 0 {
		// Keep existing archived references when selected, and remove unchecked rows.
		selected := make([]int64, 0, len(plan.Targets))
		for _, target := range plan.Targets {
			selected = append(selected, target.TemplateID)
		}
		ids, err := json.Marshal(selected)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM install_plan_targets WHERE plan_id = ?
			AND template_id NOT IN (SELECT value FROM json_each(?))`, id, string(ids)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *Repository) InstallPlans() ([]InstallPlan, error) {
	rows, err := r.db.Query(`
		SELECT p.id, p.name, p.start_date, p.end_date, t.id, t.name, pt.target_count, t.archived
		FROM install_plans p
		JOIN install_plan_targets pt ON pt.plan_id = p.id
		JOIN install_templates t ON t.id = pt.template_id
		ORDER BY p.start_date DESC, p.id DESC, t.name, t.id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var plans []InstallPlan
	for rows.Next() {
		var plan InstallPlan
		var target InstallTarget
		if err := rows.Scan(&plan.ID, &plan.Name, &plan.StartDate, &plan.EndDate, &target.TemplateID, &target.TemplateName, &target.Count, &target.Archived); err != nil {
			return nil, err
		}
		if len(plans) == 0 || plans[len(plans)-1].ID != plan.ID {
			plans = append(plans, plan)
		}
		current := &plans[len(plans)-1]
		current.Targets = append(current.Targets, target)
	}
	return plans, rows.Err()
}
