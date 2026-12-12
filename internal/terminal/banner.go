package terminal

import (
	"os"
	"strings"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

// Interactive checks both streams independently of color and cursor support.
// A dumb terminal can still display a plain prompt.
func Interactive() bool {
	for _, file := range []*os.File{os.Stdin, os.Stdout} {
		if _, err := unix.IoctlGetWinsize(int(file.Fd()), unix.TIOCGWINSZ); err != nil {
			return false
		}
	}
	return true
}

const wordmark = `███████▄  ████████  ███████▄  ████████  ██    ██  ██████  ██████████
██    ██  ██        ██    ██  ██        ██  ▄██▀    ██        ██
██    ██  ██        ██    ██  ██        ██▄██▀      ██        ██
███████▀  ██████    ███████▀  ██████    ████▄       ██        ██
██        ██        ██  ▀██▄  ██        ██ ▀██▄     ██        ██
██        ██        ██    ██  ██        ██   ▀██    ██        ██
██        ████████  ██    ██  ██        ██    ██  ██████      ██`

func Banner() string {
	_, disabled := os.LookupEnv("NO_COLOR")
	v := terminal(disabled)
	v.banner()
	return v.String()
}

func (v *view) banner() {
	first, _, _ := strings.Cut(wordmark, "\n")
	if !v.tty || v.width < utf8.RuneCountInString(first) {
		v.line("PERFKIT")
	} else if v.color {
		v.line("\033[1m%s", v.paint(purple, wordmark))
	} else {
		v.line("%s", wordmark)
	}
	v.line("Type help for commands.")
}
