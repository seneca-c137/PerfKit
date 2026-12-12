package terminal

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestBanner(t *testing.T) {
	first, _, _ := strings.Cut(wordmark, "\n")
	width := utf8.RuneCountInString(first)
	for _, row := range strings.Split(wordmark, "\n") {
		if n := utf8.RuneCountInString(row); n > width || n > 80 {
			t.Fatalf("wordmark line too wide: %d", n)
		}
	}
	const hint = "\nType help for commands.\n"
	for _, tc := range []struct {
		name       string
		width      int
		tty, color bool
		title      string
	}{
		{"purple", 79, true, true, "\033[1m\033[38;5;141m" + wordmark + "\033[0m"},
		{"uncolored", 79, true, false, wordmark},
		{"narrow", width - 1, true, true, "PERFKIT"},
		{"dumb", 79, false, false, "PERFKIT"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := view{width: tc.width, tty: tc.tty, color: tc.color}
			v.banner()
			if got := v.String(); got != tc.title+hint {
				t.Fatalf("unexpected banner %q", got)
			}
		})
	}
}
