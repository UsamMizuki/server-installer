package templates

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Templates include saved credentials as requested; targets are supplied per run.
type Template struct {
	ID                                                          int64 `json:"-"`
	Password, Passphrase                                        string
	Name, Script, ScriptDir, AttachmentDir, User, KeyPath       string
	Files                                                       []string
	UseKey, Verify                                              bool
	Concurrency, MaxConcurrency, ConnectSeconds, ExecuteSeconds int
}

func Replace(file, oldName string, t Template) error {
	t.Name = strings.TrimSpace(t.Name)
	if t.Name == "" {
		return fmt.Errorf("模板名称不能为空")
	}
	all, err := List(file)
	if err != nil {
		return err
	}
	index := -1
	for i, old := range all {
		if old.Name == oldName {
			index = i
		}
		if old.Name == t.Name && old.Name != oldName {
			return fmt.Errorf("已存在同名模板")
		}
	}
	if index < 0 {
		return fmt.Errorf("模板已不存在，请刷新列表")
	}
	all[index] = t
	sort.Slice(all, func(i, j int) bool { return all[i].Name < all[j].Name })
	return write(file, all)
}

func List(file string) ([]Template, error) {
	data, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var all []Template
	err = json.Unmarshal(data, &all)
	return all, err
}
func Save(file string, t Template) error {
	t.Name = strings.TrimSpace(t.Name)
	if t.Name == "" {
		return fmt.Errorf("模板名称不能为空")
	}
	all, err := List(file)
	if err != nil {
		return err
	}
	found := false
	for i, old := range all {
		if old.Name == t.Name {
			all[i] = t
			found = true
			break
		}
	}
	if !found {
		all = append(all, t)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].Name < all[j].Name })
	return write(file, all)
}
func Delete(file, name string) error {
	all, err := List(file)
	if err != nil {
		return err
	}
	out := make([]Template, 0, len(all))
	for _, t := range all {
		if t.Name != name {
			out = append(out, t)
		}
	}
	return write(file, out)
}
func write(file string, all []Template) error {
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(all, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(file), "templates-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), file)
}
