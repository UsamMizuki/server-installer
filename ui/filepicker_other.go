//go:build !windows

package ui

import "fmt"

func chooseFiles() ([]string, error) {
	return nil, fmt.Errorf("原生多选仅在 Windows 支持，请使用批量路径输入")
}
