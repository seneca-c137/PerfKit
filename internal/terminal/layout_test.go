package terminal

import (
	"strings"
	"testing"

	"perfkit/internal/collectors"
	"perfkit/internal/runs"
)

func TestCellPadding(t *testing.T) {
	s := "\033[38;5;141m界e\u0301\033[0m"
	if cells(s) != 3 || right(s, 5) != "  "+s || left(s, 5) != s+"  " {
		t.Fatal("incorrect styled cell width")
	}
}

func TestAlignedReport(t *testing.T) {
	cpu := []float64{4.3, 131.5, 0}
	p := &collectors.Process{PID: 12345}
	for i := range cpu {
		p.Points = append(p.Points, collectors.Point{RSS: int64(123+i*500) << 20, Threads: 10 + i, CPU: &cpu[i]})
	}
	r := runs.Result{URL: "http://localhost/" + strings.Repeat("界", 40), Count: 2, Success: 2, Process: p, Samples: []collectors.Fields{
		{"total_ms": 100.0, "server_ms": 50.0, "tcp_ms": 25.0, "dns_ms": 0.0},
		{"total_ms": 100.0, "server_ms": 50.0, "tcp_ms": 25.0, "dns_ms": 0.0},
	}}
	for _, width := range []int{40, 59, 60, 79, 80} {
		plain := view{width: width}
		plain.summary(r)
		styled := view{width: width, color: true}
		styled.summary(r)
		if !strings.Contains(styled.String(), "\033[") || sgr.ReplaceAllString(styled.String(), "") != plain.String() {
			t.Fatalf("styles moved columns at %d", width)
		}
		trendCount := 0
		for _, line := range strings.Split(plain.String(), "\n") {
			if cells(line) > width {
				t.Errorf("%d: overflow %q", width, line)
			}
			if width >= 59 {
				if strings.HasPrefix(line, "TLS handshake") {
					want := left("TLS handshake", width-12) + "n/a      n/a"
					if line != want {
						t.Errorf("missing phase %q want %q", line, want)
					}
				}
				if strings.HasPrefix(line, "Response wait") && strings.Contains(line, "%") {
					if cells(line) != width || !strings.Contains(line, bar(.5, width-38)) || !strings.HasSuffix(line, "50.00 ms    50.0%") {
						t.Errorf("phase %q", line)
					}
				}
			}
			if strings.HasPrefix(line, "  Trend") || width >= 79 && (strings.HasPrefix(line, "CPU ") && !strings.HasPrefix(line, "CPU is") || strings.HasPrefix(line, "RSS ") || strings.HasPrefix(line, "Threads ")) {
				i := strings.IndexAny(line, "▁▂▃▄▅▆▇█")
				trendCount++
				want := 9
				if width >= 79 {
					want = 57
				}
				if i < 0 || cells(line[:i]) != want {
					t.Errorf("trend at %d: %q", width, line)
				}
			}
		}
		if trendCount != 3 {
			t.Errorf("%d: %d trends", width, trendCount)
		}
	}
}
