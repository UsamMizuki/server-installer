package ui

import (
	"path/filepath"
	"runtime"
	"strings"
)

func (u *application) addAttachments(paths []string) {
	seen := make(map[string]bool, len(u.attachments)+len(paths))
	key := func(p string) string {
		if absolute, err := filepath.Abs(p); err == nil {
			p = absolute
		}
		p = filepath.Clean(p)
		if runtime.GOOS == "windows" {
			p = strings.ToLower(p)
		}
		return p
	}
	for _, p := range u.attachments {
		seen[key(p)] = true
	}
	for _, p := range paths {
		if p == "" || seen[key(p)] {
			continue
		}
		seen[key(p)] = true
		u.attachments = append(u.attachments, p)
	}
	if len(u.attachments) > 0 {
		u.files.SetText(strings.Join(u.attachments, "\n"))
	}
}
