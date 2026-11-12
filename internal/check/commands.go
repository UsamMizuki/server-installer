package check

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Command struct {
	Name, Body     string
	TimeoutSeconds int
}

func (c Command) Validate() error {
	if strings.TrimSpace(c.Name) == "" || strings.TrimSpace(c.Body) == "" {
		return fmt.Errorf("请填写命令名称和内容")
	}
	if c.TimeoutSeconds < 1 || c.TimeoutSeconds > 86400 {
		return fmt.Errorf("超时范围为 1 到 86400 秒")
	}
	return nil
}
func Load(file string) ([]Command, error) {
	data, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var commands []Command
	err = json.Unmarshal(data, &commands)
	return commands, err
}
func Save(file, original string, c Command) error {
	if err := c.Validate(); err != nil {
		return err
	}
	all, err := Load(file)
	if err != nil {
		return err
	}
	found := -1
	for i, v := range all {
		if v.Name == original {
			found = i
		}
		if v.Name == c.Name && v.Name != original {
			return fmt.Errorf("命令名称已存在")
		}
	}
	if found >= 0 {
		all[found] = c
	} else {
		all = append(all, c)
	}
	return write(file, all)
}
func Delete(file, name string) error {
	all, err := Load(file)
	if err != nil {
		return err
	}
	var out []Command
	for _, c := range all {
		if c.Name != name {
			out = append(out, c)
		}
	}
	return write(file, out)
}
func write(file string, all []Command) error {
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(all, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(file), "commands-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), file)
}
