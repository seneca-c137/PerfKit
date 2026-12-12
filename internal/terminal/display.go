package terminal

import (
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/sys/unix"

	"perfkit/internal/runs"
)

const (
	purple = 141
	cyan   = 81
	blue   = 75
	green  = 78
	amber  = 215
	red    = 203
	gray   = 245
)

type view struct {
	strings.Builder
	width, height, section int
	tty, color             bool
}

func terminal(noColor bool) *view {
	v := &view{width: 84}
	size, err := unix.IoctlGetWinsize(int(os.Stdout.Fd()), unix.TIOCGWINSZ)
	if err == nil && os.Getenv("TERM") != "dumb" && os.Getenv("CI") == "" {
		v.tty = true
		v.color = !noColor && os.Getenv("NO_COLOR") == ""
		v.height = int(size.Row)
		if v.height == 0 {
			v.height = 24
		}
		if size.Col > 0 {
			v.width = min(96, int(size.Col)-1)
		}
	}
	return v
}

func (v *view) paint(c int, s string) string {
	if !v.color {
		return s
	}
	return fmt.Sprintf("\033[38;5;%dm%s\033[0m", c, s)
}

func (v *view) line(format string, args ...any) {
	fmt.Fprintf(&v.Builder, format+"\n", args...)
}

func (v *view) title(label string) {
	v.section++
	head := fmt.Sprintf("%02d  %s", v.section, label)
	v.line("\n%s %s", v.paint(cyan, head), v.paint(gray, strings.Repeat("─", max(0, v.width-cells(head)-1))))
}

func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
}

func bar(frac float64, width int) string {
	n := int(math.Round(min(1, max(0, frac)) * float64(width)))
	return strings.Repeat("█", n) + strings.Repeat("░", width-n)
}

func spark(values []float64, width int) string {
	if len(values) < 2 {
		return ""
	}
	lo, hi := slices.Min(values), slices.Max(values)
	levels := []rune("▁▂▃▄▅▆▇█")
	var b strings.Builder
	n := min(width, len(values))
	for i := 0; i < n; i++ {
		peak := slices.Max(values[i*len(values)/n : (i+1)*len(values)/n])
		level := 0
		if hi > lo {
			level = int(math.Round(7 * (peak - lo) / (hi - lo)))
		}
		b.WriteRune(levels[level])
	}
	return b.String()
}

func number(value any) string {
	if f, ok := value.(float64); ok {
		return fmt.Sprintf("%.2f", f)
	}
	return "n/a"
}

func (v *view) trend(r runs.Result) {
	times := latencies(r)
	if len(times) > 1 {
		v.line("Latency  %s", v.paint(amber, spark(times, max(1, v.width-10))))
	}
}

type Dashboard struct {
	noColor bool
	rows    int
}

func NewDashboard(noColor bool) *Dashboard { return &Dashboard{noColor: noColor} }

// The cursor rests on the last dashboard row. Erase only the rows
// we printed, leaving the prompt and earlier terminal output intact.
func (d *Dashboard) clear() string {
	if d.rows == 0 {
		return ""
	}
	erase := "\r\033[2K" + strings.Repeat("\033[1A\033[2K", d.rows-1)
	d.rows = 0
	return erase
}

func (d *Dashboard) Close() {
	if d.rows > 0 {
		fmt.Print(d.clear())
	}
}

// Clip before a line wraps, ignoring the color sequences emitted by paint.
func fitLine(line string, width int) string {
	escape := false
	for i, r := range line {
		if r == '\033' {
			escape = true
		}
		if escape {
			if r == 'm' {
				escape = false
			}
			continue
		}
		if width == 0 {
			if strings.Contains(line[:i], "\033") {
				return line[:i] + "\033[0m"
			}
			return line[:i]
		}
		width--
	}
	return line
}

func (d *Dashboard) frame(lines []string, width int) string {
	erase := d.clear()
	for i, line := range lines {
		lines[i] = fitLine(line, width)
	}
	d.rows = len(lines)
	return erase + strings.Join(lines, "\r\n")
}

func (d *Dashboard) Draw(r runs.Result, total int) {
	v := terminal(d.noColor)
	if !v.tty || v.width < 48 || (v.height > 0 && v.height < 8) {
		d.Close()
		return
	}
	fmt.Print(d.frame(v.live(r, total), v.width))
}
