package history

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"server-installer/internal/task"
	"strconv"
	"strings"
	"time"
)

const layout = time.RFC3339Nano

type Filter struct {
	From, To time.Time
	State    task.State
}

func (r *Repository) Save(rec task.Record) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	files, _ := json.Marshal(rec.Files)
	_, err = tx.Exec("INSERT INTO tasks VALUES (?,?,?,?,?,?)", rec.ID, rec.Name, rec.Script, string(files), rec.Start.Format(layout), rec.End.Format(layout))
	if err != nil {
		return err
	}
	for _, s := range rec.Results {
		if s.LogPath != "" {
			s.Log = ""
		}
		_, err = tx.Exec("INSERT INTO results VALUES (?,?,?,?,?,?,?,?)", rec.ID, s.Address, string(s.State), s.Start.Format(layout), s.End.Format(layout), s.ExitCode, s.Error, s.Log)
		if err != nil {
			return err
		}
		if s.LogPath != "" {
			f, e := os.Open(s.LogPath)
			if e != nil {
				if os.IsNotExist(e) && s.LogBytes == 0 {
					continue
				}
				return e
			}
			buffer := make([]byte, 64*1024)
			seq := 0
			for {
				n, re := io.ReadFull(f, buffer)
				if n > 0 {
					_, e = tx.Exec("INSERT INTO log_chunks VALUES (?,?,?,?)", rec.ID, s.Address, seq, buffer[:n])
					if e != nil {
						f.Close()
						return e
					}
					seq++
				}
				if re == io.EOF || re == io.ErrUnexpectedEOF {
					break
				}
				if re != nil {
					f.Close()
					return re
				}
			}
			if e = f.Close(); e != nil {
				return e
			}
		}
	}
	return tx.Commit()
}
func (r *Repository) List(f Filter) ([]task.Record, error)        { return r.list(f, true) }
func (r *Repository) ListSummary(f Filter) ([]task.Record, error) { return r.list(f, false) }
func (r *Repository) list(f Filter, logs bool) ([]task.Record, error) {
	rows, err := r.db.Query("SELECT id,name,script,files,start,end FROM tasks ORDER BY start DESC")
	if err != nil {
		return nil, err
	}
	var all []task.Record
	for rows.Next() {
		var rec task.Record
		var files, start, end string
		if err = rows.Scan(&rec.ID, &rec.Name, &rec.Script, &files, &start, &end); err != nil {
			rows.Close()
			return nil, err
		}
		rec.Start, _ = time.Parse(layout, start)
		rec.End, _ = time.Parse(layout, end)
		json.Unmarshal([]byte(files), &rec.Files)
		if !f.From.IsZero() && rec.Start.Before(f.From) {
			continue
		}
		if !f.To.IsZero() && !rec.Start.Before(f.To) {
			continue
		}
		all = append(all, rec)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	var out []task.Record
	for _, rec := range all {
		results, e := r.ResultsSummary(rec.ID)
		if e == nil && logs {
			results, e = r.Results(rec.ID)
		}
		if e != nil {
			return nil, e
		}
		for _, s := range results {
			if f.State == "" || s.State == f.State {
				rec.Results = append(rec.Results, s)
			}
		}
		if f.State == "" || len(rec.Results) > 0 {
			out = append(out, rec)
		}
	}
	return out, nil
}
func (r *Repository) ResultsSummary(id string) ([]task.Result, error) {
	rows, err := r.db.Query("SELECT address,state,start,end,exit_code,error FROM results WHERE task_id=? ORDER BY address", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []task.Result
	for rows.Next() {
		var v task.Result
		var start, end string
		if err = rows.Scan(&v.Address, &v.State, &start, &end, &v.ExitCode, &v.Error); err != nil {
			return nil, err
		}
		v.Start, _ = time.Parse(layout, start)
		v.End, _ = time.Parse(layout, end)
		out = append(out, v)
	}
	return out, rows.Err()
}
func (r *Repository) Results(id string) ([]task.Result, error) {
	out, err := r.ResultsSummary(id)
	if err != nil {
		return nil, err
	}
	for i := range out {
		out[i].Log, err = r.Log(id, out[i].Address)
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}
func (r *Repository) Delete(id string) error {
	_, err := r.db.Exec("DELETE FROM tasks WHERE id=?", id)
	return err
}
func (r *Repository) SuccessCount() (int, error) {
	var n int
	err := r.db.QueryRow("SELECT COUNT(*) FROM results WHERE state=?", task.Success).Scan(&n)
	return n, err
}

// Prevent CSV formula execution when opened in Excel.
func cell(s string) string {
	if strings.ContainsAny(strings.TrimLeft(s, " \t\r\n")[:min(1, len(strings.TrimLeft(s, " \t\r\n")))], "=+-@") || strings.HasPrefix(s, "\t") || strings.HasPrefix(s, "\r") {
		return "'" + s
	}
	return s
}
func Export(w io.Writer, records []task.Record) error { return export(w, records, nil) }
func (r *Repository) Export(w io.Writer, records []task.Record) error {
	return export(w, records, r.Log)
}
func export(w io.Writer, records []task.Record, load func(string, string) (string, error)) error {
	if _, err := io.WriteString(w, "\xef\xbb\xbf"); err != nil {
		return err
	}
	c := csv.NewWriter(w)
	c.UseCRLF = true
	if err := c.Write([]string{"任务", "开始时间", "结束时间", "脚本", "附件", "服务器", "结果", "耗时秒", "退出码", "错误", "日志"}); err != nil {
		return err
	}
	for _, r := range records {
		for _, s := range r.Results {
			if load != nil {
				var err error
				s.Log, err = load(r.ID, s.Address)
				if err != nil {
					return err
				}
			}
			row := []string{r.Name, r.Start.Format(layout), r.End.Format(layout), r.Script, strings.Join(r.Files, ";"), s.Address, string(s.State), fmt.Sprintf("%.3f", s.End.Sub(s.Start).Seconds()), strconv.Itoa(s.ExitCode), s.Error, s.Log}
			for i := range row {
				row[i] = cell(row[i])
			}
			if err := c.Write(row); err != nil {
				return err
			}
		}
	}
	c.Flush()
	return c.Error()
}

func (r *Repository) Log(id, address string) (string, error) {
	rows, err := r.db.Query("SELECT data FROM log_chunks WHERE task_id=? AND address=? ORDER BY seq", id, address)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for rows.Next() {
		var data []byte
		if err = rows.Scan(&data); err != nil {
			rows.Close()
			return "", err
		}
		b.Write(data)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return "", err
	}
	if b.Len() > 0 {
		return b.String(), nil
	}
	var text string
	err = r.db.QueryRow("SELECT log FROM results WHERE task_id=? AND address=?", id, address).Scan(&text)
	return text, err
}

// LogPage reads at most a fixed page, including legacy single-TEXT records.
func (r *Repository) LogPage(id, address string, offset, limit int) (string, int, error) {
	var size int
	err := r.db.QueryRow("SELECT COALESCE(SUM(length(data)),0) FROM log_chunks WHERE task_id=? AND address=?", id, address).Scan(&size)
	if err != nil {
		return "", 0, err
	}
	if limit < 1 || limit > 64*1024 {
		limit = 32 * 1024
	}
	offset = max(0, min(offset, size))
	if size == 0 {
		err = r.db.QueryRow("SELECT length(CAST(log AS BLOB)) FROM results WHERE task_id=? AND address=?", id, address).Scan(&size)
		if err != nil {
			return "", 0, err
		}
		offset = max(0, min(offset, size))
		var data []byte
		err = r.db.QueryRow("SELECT substr(CAST(log AS BLOB),?,?) FROM results WHERE task_id=? AND address=?", offset+1, limit, id, address).Scan(&data)
		return strings.ToValidUTF8(string(data), "�"), size, err
	}
	first, last := offset/(64*1024), (offset+limit-1)/(64*1024)
	rows, err := r.db.Query("SELECT data FROM log_chunks WHERE task_id=? AND address=? AND seq BETWEEN ? AND ? ORDER BY seq", id, address, first, last)
	if err != nil {
		return "", 0, err
	}
	defer rows.Close()
	var data []byte
	for rows.Next() {
		var chunk []byte
		if err = rows.Scan(&chunk); err != nil {
			return "", 0, err
		}
		data = append(data, chunk...)
	}
	start := offset - first*64*1024
	start = min(start, len(data))
	data = data[start:min(len(data), start+limit)]
	return strings.ToValidUTF8(string(data), "�"), size, rows.Err()
}
