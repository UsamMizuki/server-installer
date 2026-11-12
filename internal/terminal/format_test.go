package terminal

import (
	"reflect"
	"strings"
	"testing"
)

func TestTerminalFormatting(t *testing.T) {
	for _, c := range []struct {
		input string
		want  []string
	}{{"a\tb", []string{"a       b"}}, {"中文\tx", []string{"中文    x"}}, {"\x1b[31mERROR\x1b[0m\n", []string{"ERROR"}}, {"Downloading 10%\r\x1b[2KDownloading 100%", []string{"Downloading 100%"}}, {"abc\bX\r\nnext", []string{"abX", "next"}}, {"\x1b]0;title\ahello", []string{"hello"}}} {
		if got := Lines(c.input); !reflect.DeepEqual(got, c.want) {
			t.Fatalf("%q -> %q want %q", c.input, got, c.want)
		}
	}
}
func TestMixedLanguageGrid(t *testing.T) {
	runs := Runs("中文    OK")
	if len(runs) != 2 || runs[0].Monospace || !runs[1].Monospace || runs[1].Column != 4 {
		t.Fatalf("misaligned CJK runs: %+v", runs)
	}
	if got := Lines(strings.Repeat("x", 100000)); len(got[0]) > 1200 {
		t.Fatal("unbounded terminal line")
	}
}
