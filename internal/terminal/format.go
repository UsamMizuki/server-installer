// Package terminal normalizes common non-interactive shell output for display.
// Raw output is kept separately; this is not a full-screen VT100 emulator.
package terminal

import (
	"github.com/mattn/go-runewidth"
	"strconv"
	"strings"
	"unicode"
)

var widths = &runewidth.Condition{EastAsianWidth: false}

func Width(r rune) int {
	if unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) {
		return 0
	}
	return max(0, widths.RuneWidth(r))
}
func Lines(text string) []string {
	input := []rune(text)
	var out []string
	var line []rune
	cursor := 0
	put := func(r rune) {
		if cursor >= 1200 {
			return
		}
		for len(line) <= cursor {
			line = append(line, ' ')
		}
		line[cursor] = r
		cursor++
	}
	for i := 0; i < len(input); i++ {
		r := input[i]
		switch r {
		case '\x1b':
			if i+1 >= len(input) {
				continue
			}
			i++
			kind := input[i]
			if kind == '[' {
				start := i + 1
				for i+1 < len(input) {
					i++
					final := input[i]
					if final >= 0x40 && final <= 0x7e {
						arg := string(input[start:i])
						n, _ := strconv.Atoi(arg)
						switch final {
						case 'K':
							if n == 2 {
								line = nil
							} else if n == 1 {
								for k := 0; k < min(cursor+1, len(line)); k++ {
									line[k] = ' '
								}
							} else if cursor < len(line) {
								line = line[:cursor]
							}
						case 'G':
							cursor = max(0, min(1200, n-1))
						case 'C':
							cursor = min(1200, cursor+max(1, n))
						case 'D':
							cursor = max(0, cursor-max(1, n))
						}
						break
					}
				}
			} else if kind == ']' {
				for i+1 < len(input) {
					i++
					if input[i] == '\a' {
						break
					}
					if input[i] == '\x1b' && i+1 < len(input) && input[i+1] == '\\' {
						i++
						break
					}
				}
			}
		case '\n':
			out = append(out, string(line))
			line = nil
			cursor = 0
		case '\r':
			cursor = 0
		case '\b':
			cursor = max(0, cursor-1)
		case '\t':
			col := 0
			for _, v := range line[:min(cursor, len(line))] {
				col += Width(v)
			}
			for n := 8 - col%8; n > 0; n-- {
				put(' ')
			}
		default:
			if r >= 32 && r != 127 {
				put(r)
			}
		}
	}
	if len(line) > 0 || len(out) == 0 {
		out = append(out, string(line))
	}
	return out
}

type Run struct {
	Text      string
	Column    int
	Monospace bool
}

// CJK and ASCII runs are independently anchored to terminal cell positions.
func Runs(text string) []Run {
	var out []Run
	var b strings.Builder
	column, start := 0, 0
	mono := true
	flush := func() {
		if b.Len() > 0 {
			out = append(out, Run{b.String(), start, mono})
			b.Reset()
		}
	}
	for _, r := range text {
		w := Width(r)
		nextMono := w != 2
		if w == 0 {
			nextMono = mono
		}
		if b.Len() > 0 && nextMono != mono {
			flush()
			start = column
		}
		if b.Len() == 0 {
			start = column
			mono = nextMono
		}
		b.WriteRune(r)
		column += w
	}
	flush()
	return out
}
