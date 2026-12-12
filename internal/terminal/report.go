package terminal

import (
	"fmt"
	"slices"
	"strings"

	"perfkit/internal/runs"
)

func Render(r runs.Result, noColor bool) {
	v := terminal(noColor)
	v.summary(r)
	fmt.Print(v.String())
}

func (v *view) summary(r runs.Result) {
	status := v.paint(green, "✓ COLLECTION COMPLETE")
	if r.Interrupted {
		status = v.paint(amber, "INTERRUPTED")
	} else if r.Process != nil && r.Process.Warning != "" {
		status = v.paint(amber, "PARTIAL PROCESS DATA")
	}
	v.line("\n%s   %s", v.paint(purple, "◆ PERFKIT"), status)
	v.text(0, "GET "+clean(r.URL))
	failureColor := gray
	if r.Failed > 0 {
		failureColor = red
	}
	v.line("Requests %d   %s   %s", r.Count, v.paint(green, fmt.Sprintf("Successful %d", r.Success)), v.paint(failureColor, fmt.Sprintf("Failed %d", r.Failed)))
	if r.Duration > 0 {
		v.line("Duration %.3fs   Throughput %.2f req/s", r.Duration, float64(r.Count)/r.Duration)
	}
	if r.Count == 1 && len(r.Samples) == 1 {
		s := r.Samples[0]
		v.line("Outcome   %s", clean(fmt.Sprint(s["outcome"])))
		for _, k := range []string{"status", "remote_ip", "http_version", "redirects", "download_bytes", "download_speed_bytes_per_sec", "error"} {
			if val := s[k]; val != nil && val != "" {
				v.text(0, fmt.Sprintf("  %s  %s", strings.ReplaceAll(k, "_", " "), clean(fmt.Sprint(val))))
			}
		}
	}
	if r.Count > 0 {
		v.title("LATENCY  /  ms")
		keys := []string{"min_ms", "average_ms", "p50_ms", "p95_ms", "p99_ms", "max_ms"}
		labels := []string{"Min", "Avg", "P50", "P95", "P99", "Max"}
		if v.width >= 75 {
			v.line("%-14s %9s %9s %9s %9s %9s %9s", "Metric", "Min", "Avg", "P50", "P95", "P99", "Max")
		}
		for _, row := range [][2]string{{"Total", "total_ms"}, {"TTFB", "first_byte_ms"}, {"Response wait", "server_ms"}, {"Download", "download_ms"}} {
			m := r.Stats[row[1]]
			if v.width >= 75 {
				fmt.Fprintf(&v.Builder, "%-14s", row[0])
				for _, k := range keys {
					fmt.Fprintf(&v.Builder, " %9s", number(m[k]))
				}
				v.WriteByte('\n')
			} else {
				v.line("%s", row[0])
				for i, k := range keys {
					fmt.Fprintf(&v.Builder, "  %s %s", labels[i], number(m[k]))
					if i%3 == 2 {
						v.WriteByte('\n')
					}
				}
			}
		}
		v.trend(r)
	}
	biggest, share := v.phases(r)
	v.resources(r.Process)
	v.title("FINDINGS")
	if r.Count == 0 {
		v.line("No completed requests.")
	}
	if biggest != "" {
		v.text(0, fmt.Sprintf("Largest measured phase: %s (%.1f%% of total time).", biggest, share))
	}
	if r.Failed > 0 {
		counts := map[string]int{}
		for _, s := range r.Samples {
			if s["outcome"] == "Success" {
				continue
			}
			label := fmt.Sprint(s["outcome"])
			if s["status"] != nil {
				label += fmt.Sprintf(" (%v)", s["status"])
			}
			counts[clean(label)]++
		}
		var names []string
		for k := range counts {
			names = append(names, k)
		}
		slices.Sort(names)
		for _, k := range names {
			v.line("%s  %s", v.paint(red, fmt.Sprintf("! %d", counts[k])), k)
		}
	}
	if r.Process != nil && len(r.Process.Points) < 2 && r.Process.Warning == "" {
		v.line("CPU needs a longer observation window.")
	}
	if r.Count > 0 && biggest == "" && r.Failed == 0 {
		v.line("No phase timings available.")
	}
	v.title("NEXT STEPS")
	if r.Failed > 0 {
		v.line("Review failed attempts in samples.ndjson.")
	}
	advice := map[string]string{"DNS lookup": "Check resolver timings.", "TCP connect": "Check network latency and connection setup.", "TLS handshake": "Inspect handshake timing and connection reuse.", "Request setup": "Inspect client setup and request transmission.", "Response wait": "Compare server traces with network timing and downstream calls.", "Download": "Check payload size and transfer speed."}
	if note := advice[biggest]; note != "" {
		v.text(0, note)
	}
	if r.Process != nil && len(r.Process.Points) < 2 && r.Process.Warning == "" {
		v.line("Use --count 5 --interval 1 for more CPU samples.")
	}
	if biggest == "" && r.Failed == 0 {
		v.line("Repeat collection to gather timing samples.")
	}
	if r.ID != "" {
		v.line("\n%s  %s", v.paint(gray, "Run"), clean(r.ID))
	}
	v.line("%s", v.paint(gray, "View again   perfkit report latest"))
}

// Use one denominator across all attempts. Missing phases have no measured
// contribution. TTFB is cumulative and must never be added to these phases.
func (v *view) phases(r runs.Result) (string, float64) {
	if r.Count == 0 {
		return "", 0
	}
	v.title("TIME BREAKDOWN  /  mean per attempt")
	keys := [][2]string{{"DNS lookup", "dns_ms"}, {"TCP connect", "tcp_ms"}, {"TLS handshake", "tls_ms"}, {"Request setup", "request_ms"}, {"Response wait", "server_ms"}, {"Download", "download_ms"}}
	sums := make([]float64, len(keys))
	seen := make([]bool, len(keys))
	total, other := 0.0, 0.0
	for _, s := range r.Samples {
		t, ok := s["total_ms"].(float64)
		if !ok {
			continue
		}
		total += t
		used := 0.0
		for i, k := range keys {
			if x, ok := s[k[1]].(float64); ok {
				sums[i] += x
				used += x
				seen[i] = true
			}
		}
		other += max(0, t-used)
	}
	label := ""
	peak := 0.0
	var rows []phaseRow
	row := func(name string, sum float64) {
		frac := 0.0
		if total > 0 {
			frac = sum / total
		}
		rows = append(rows, phaseRow{name: name, average: fmt.Sprintf("%.2f ms", sum/float64(r.Count)), share: fmt.Sprintf("%.1f%%", frac*100), fraction: frac, available: true})
	}
	for i, k := range keys {
		if !seen[i] {
			na := v.paint(gray, "n/a")
			rows = append(rows, phaseRow{name: k[0], average: na, share: na})
			continue
		}
		row(k[0], sums[i])
		if sums[i] > peak {
			peak = sums[i]
			label = k[0]
		}
	}
	if other > 0 {
		row("Other", other)
	}
	v.phaseTable(rows)
	if total == 0 {
		return "", 0
	}
	return label, 100 * peak / total
}
