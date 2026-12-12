package terminal

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/rivo/uniseg"

	"perfkit/internal/collectors"
)

// paint emits SGR sequences. They change style without moving the cursor.
var sgr = regexp.MustCompile("\x1b\\[[0-9;]*m")

func cells(s string) int {
	return uniseg.StringWidth(sgr.ReplaceAllString(s, ""))
}

func left(s string, width int) string {
	return s + strings.Repeat(" ", max(0, width-cells(s)))
}

func right(s string, width int) string {
	return strings.Repeat(" ", max(0, width-cells(s))) + s
}

type phaseRow struct {
	name, average, share string
	fraction             float64
	available            bool
}

func (v *view) phaseTable(rows []phaseRow) {
	nameWidth, timeWidth, pctWidth := 13, 12, 7
	for _, r := range rows {
		nameWidth = max(nameWidth, cells(r.name))
		timeWidth = max(timeWidth, cells(r.average))
		pctWidth = max(pctWidth, cells(r.share))
	}
	graphWidth := v.width - nameWidth - timeWidth - pctWidth - 6
	stacked := graphWidth < 10
	if stacked {
		graphWidth = max(1, v.width-2)
	}
	numbers := func(a, b string) string { return right(a, timeWidth) + "  " + right(b, pctWidth) }
	header := numbers("Avg", "Share")
	splitNumbers := v.width < nameWidth+1+cells(header)
	if splitNumbers {
		v.line("%s", right(header, v.width))
	} else if stacked {
		v.line("%s", left("Phase", v.width-cells(header))+header)
	} else {
		v.line("%s  %s  %s", left("Phase", nameWidth), left("0–100%", graphWidth), header)
	}
	for _, r := range rows {
		graph := strings.Repeat(" ", graphWidth)
		if r.available {
			graph = v.paint(cyan, bar(r.fraction, graphWidth))
		}
		values := numbers(r.average, r.share)
		if stacked {
			if splitNumbers {
				v.line("%s", r.name)
				v.line("%s", right(values, v.width))
			} else {
				v.line("%s%s", left(r.name, v.width-cells(values)), values)
			}
			if r.available {
				v.line("  %s", graph)
			}
		} else {
			v.line("%s  %s  %s", left(r.name, nameWidth), graph, values)
		}
	}
}

func (v *view) resources(p *collectors.Process) {
	if p == nil || len(p.Points) == 0 {
		return
	}
	v.title(fmt.Sprintf("PROCESS  /  PID %d  /  Samples %d", p.PID, len(p.Points)))
	metrics := processMetrics(p)
	header := [4]string{"Current", "Avg", "Peak", "Min"}
	rows := make([][4]string, len(metrics))
	widths := [4]int{10, 10, 10, 10}
	for i, m := range metrics {
		vals := m.values
		if len(vals) == 0 {
			for j := range header {
				rows[i][j] = v.paint(gray, "n/a")
			}
			continue
		}
		for j, x := range []float64{vals[len(vals)-1], m.avg, slices.Max(vals), slices.Min(vals)} {
			value := fmt.Sprintf("%.1f%s", x, m.unit)
			if j == 0 {
				value = v.paint(m.color, value)
			}
			rows[i][j] = value
			widths[j] = max(widths[j], cells(value))
		}
	}
	format := func(name string, values [4]string) string {
		line := left(name, 7)
		for j, value := range values {
			line += "  " + right(value, widths[j])
		}
		return line
	}
	head := format("Metric", header)
	trendWidth := v.width - cells(head) - 2
	inline := trendWidth >= 12
	stacked := cells(head) > v.width
	if inline {
		head += "  Trend"
	}
	if !stacked {
		v.line("%s", head)
	}
	if !inline {
		trendWidth = max(1, v.width-9)
	}
	for i, m := range metrics {
		trend := spark(m.values, trendWidth)
		if trend == "" {
			trend = v.paint(gray, "n/a")
		} else {
			trend = v.paint(m.color, trend)
		}
		line := format(m.label, rows[i])
		if inline {
			v.line("%s  %s", line, trend)
			continue
		}
		if stacked {
			v.line("%s", m.label)
			for j, name := range header {
				v.line("  %s  %s", left(name, 7), right(rows[i][j], widths[j]))
			}
		} else {
			v.line("%s", line)
		}
		v.line("  Trend  %s", trend)
	}
	v.text(gray, "CPU is per logical core. RSS is resident memory.")
	if p.Warning != "" {
		v.text(amber, "Sampling stopped: "+clean(p.Warning))
	}
}

// Wrap report prose before styling so a line break never splits a color code.
func (v *view) text(color int, text string) {
	emit := func(line string) {
		if color != 0 {
			line = v.paint(color, line)
		}
		v.line("%s", line)
	}
	for v.width > 0 && cells(text) > v.width {
		g := uniseg.NewGraphemes(text)
		end, lastSpace, width := 0, 0, 0
		for g.Next() {
			width += g.Width()
			if width > v.width && end > 0 {
				break
			}
			if g.Str() == " " {
				lastSpace = end
			}
			end += len(g.Str())
		}
		if lastSpace > 0 {
			end = lastSpace
		}
		emit(text[:end])
		text = strings.TrimLeft(text[end:], " ")
	}
	emit(text)
}
