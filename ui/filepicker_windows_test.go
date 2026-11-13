//go:build windows

package ui

import (
	"reflect"
	"testing"
	"unicode/utf16"
)

func TestWindowsMultiFileSelection(t *testing.T) {
	for _, tc := range []struct {
		name      string
		selection string
		want      []string
	}{
		{"cancel", "\x00\x00", nil},
		{"single", "C:\\安装文件\\配置 文件.conf\x00\x00", []string{`C:\安装文件\配置 文件.conf`}},
		{"multiple", "C:\\安装文件\x00包 一.tar.gz\x00配置.conf\x00data.zip\x00\x00", []string{`C:\安装文件\包 一.tar.gz`, `C:\安装文件\配置.conf`, `C:\安装文件\data.zip`}},
		{"unicode", "C:\\附件\x00📦.zip\x00安装包.rpm\x00\x00", []string{`C:\附件\📦.zip`, `C:\附件\安装包.rpm`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := decodeFileSelection(utf16.Encode([]rune(tc.selection)))
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
