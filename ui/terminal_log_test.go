package ui

import (
	"strings"
	"testing"
)

func TestTerminalLogPreservesTextAndOnlyExplicitMetadata(t *testing.T) {
	for _, text := range []string{"原始脚本输出 error 不应被自动判定为错误", "10:20:30 [WARN] [VERIFY] 中文 SHA256 校验", "2026-11-30T10:00:00Z [ERROR] [SSH] timeout", "[INFO] service started", "", "[not a structured field] stdout"} {
		var b strings.Builder
		for _, s := range parseLogMetadata(text) {
			b.WriteString(s.text)
		}
		if b.String() != text {
			t.Fatalf("log changed: %q", text)
		}
		if strings.HasPrefix(text, "原始") && len(parseLogMetadata(text)) != 1 {
			t.Fatal("unstructured text classified")
		}
	}
}
func BenchmarkTerminalLogMetadata(b *testing.B) {
	for i := 0; i < b.N; i++ {
		styledTerminalRuns("10:00:00 [INFO] [UPLOAD] 中文文件 app.tar.gz 64/128 MB")
	}
}
