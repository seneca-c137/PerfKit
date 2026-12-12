package terminal

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"perfkit/internal/collectors"
	"perfkit/internal/runs"
)

type metric struct {
	label, unit string
	color       int
	values      []float64
	avg         float64
}

func series(label, unit string, color int, values []float64) metric {
	var sum float64
	for _, x := range values {
		sum += x
	}
	return metric{label, unit, color, values, sum / float64(max(1, len(values)))}
}

func latencies(r runs.Result) []float64 {
	values := make([]float64, 0, len(r.Samples))
	for _, s := range r.Samples {
		if x, ok := s["total_ms"].(float64); ok {
			values = append(values, x)
		}
	}
	return values
}

func processMetrics(p *collectors.Process) []metric {
	if p == nil || len(p.Points) == 0 {
		return nil
	}
	var cpu, rss, threads []float64
	for _, x := range p.Points {
		if x.CPU != nil {
			cpu = append(cpu, *x.CPU)
		}
		rss = append(rss, float64(x.RSS)/(1<<20))
		threads = append(threads, float64(x.Threads))
	}
	usage := series("CPU", "%", blue, cpu)
	// Weight CPU by elapsed time, including the shorter last interval.
	first, last := p.Points[0], p.Points[len(p.Points)-1]
	if elapsed := last.At.Sub(first.At).Seconds(); elapsed > 0 && p.Hz > 0 {
		usage.avg = 100 * float64(last.Ticks-first.Ticks) / p.Hz / elapsed
	}
	return []metric{usage, series("RSS", " MiB", purple, rss), series("Threads", "", cyan, threads)}
}

func (m metric) graph(v *view) string {
	current := "n/a"
	if n := len(m.values); n > 0 {
		digits := 2
		if m.unit == "" {
			digits = 0
		}
		current = fmt.Sprintf("%.*f%s", digits, m.values[n-1], m.unit)
	}
	width := v.width - 25
	graph := spark(m.values, width)
	return fmt.Sprintf("%-9s %s %s", strings.ToUpper(m.label), v.paint(m.color, fmt.Sprintf("%-*s", width, graph)), v.paint(m.color, fmt.Sprintf("%14s", current)))
}

func (v *view) metricTable(metrics []metric) []string {
	columns := []string{"Min", "Avg", "P95", "Max"}
	if v.width >= 68 {
		columns = []string{"Min", "Avg", "P50", "P95", "P99", "Max"}
	}
	width := (v.width - 14) / len(columns)
	row := func(name string, values []string) string {
		var b strings.Builder
		fmt.Fprintf(&b, "%-14s", name)
		for _, val := range values {
			fmt.Fprintf(&b, "%*s", width, val)
		}
		return b.String()
	}
	lines := []string{v.paint(cyan, row("Metric", columns))}
	for _, m := range metrics {
		label := strings.TrimSpace(m.label + " " + strings.TrimSpace(m.unit))
		ordered := slices.Clone(m.values)
		slices.Sort(ordered)
		n := len(ordered)
		vals := make([]string, len(columns))
		for i, col := range columns {
			if n == 0 {
				vals[i] = "n/a"
				continue
			}
			var x float64
			switch col {
			case "Min":
				x = ordered[0]
			case "Avg":
				x = m.avg
			case "Max":
				x = ordered[n-1]
			case "P50":
				x = ordered[(n*50-1)/100]
			case "P95":
				x = ordered[(n*95-1)/100]
			case "P99":
				x = ordered[(n*99-1)/100]
			}
			digits := 2
			if m.unit == "" && col != "Avg" {
				digits = 0
			}
			val := fmt.Sprintf("%.*f", digits, x)
			if len(val) >= width {
				val = fmt.Sprintf("%.3g", x)
			}
			vals[i] = val
		}
		lines = append(lines, row(label, vals))
	}
	return lines
}

// Keep all current readings in view. Add the table only when it fits in full.
func (v *view) live(r runs.Result, total int) []string {
	metrics := append([]metric{series("Latency", " ms", amber, latencies(r))}, processMetrics(r.Process)...)
	elapsed := int(r.Duration)
	title := "◆ PERFKIT   API MONITOR"
	clock := fmt.Sprintf("● LIVE  %02d:%02d", elapsed/60, elapsed%60)
	header := v.paint(purple, title) + v.paint(green, fmt.Sprintf("%*s", v.width-utf8.RuneCountInString(title), clock))
	pid := ""
	if r.Process != nil {
		pid = fmt.Sprintf("  PID %d", r.Process.PID)
	}
	target := []rune("GET " + clean(r.URL))
	room := v.width - len(pid)
	if len(target) > room {
		target = append(target[:room-1], '…')
	}
	endpoint := fmt.Sprintf("%-*s%s", room, string(target), v.paint(gray, pid))
	frac := float64(r.Count) / float64(total)
	count := fmt.Sprintf("  %d/%d %4.0f%%", r.Count, total, frac*100)
	progress := v.paint(cyan, bar(frac, max(1, v.width-len(count)))) + count
	rate := float64(r.Count) / max(r.Duration, 0.000001)
	failedColor := gray
	if r.Failed > 0 {
		failedColor = red
	}
	requests := fmt.Sprintf("REQUESTS  %s   %s   %.2f/s", v.paint(green, fmt.Sprintf("%d OK", r.Success)), v.paint(failedColor, fmt.Sprintf("%d failed", r.Failed)), rate)
	footer := v.paint(gray, fmt.Sprintf("Refresh 1s%*s", v.width-10, "Ctrl+C to stop"))
	if r.Process != nil && r.Process.Warning != "" {
		footer = v.paint(amber, "Sampling stopped: "+clean(r.Process.Warning))
	}
	budget := v.height - 1
	lines := []string{header}
	if budget >= 5+len(metrics) {
		lines = append(lines, endpoint)
	}
	lines = append(lines, progress)
	if budget >= 4+len(metrics) {
		lines = append(lines, requests)
	}
	if budget >= 6+len(metrics) {
		lines = append(lines, "")
	}
	for _, m := range metrics {
		lines = append(lines, m.graph(v))
	}
	if budget >= len(lines)+len(metrics)+3 {
		lines = append(lines, v.paint(gray, strings.Repeat("─", v.width)))
		lines = append(lines, v.metricTable(metrics)...)
	}
	return append(lines, footer)
}
