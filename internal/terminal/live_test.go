package terminal

import (
	"strings"
	"testing"
	"unicode/utf8"

	"perfkit/internal/collectors"
	"perfkit/internal/runs"
)

func TestCompactLive(t *testing.T) {
	cpu := 12.5
	r := runs.Result{Count: 2, Success: 2, URL: "http://localhost/" + strings.Repeat("x", 100), Duration: 2, Samples: []collectors.Fields{{"total_ms": 4.0}, {"total_ms": 2.0}}, Process: &collectors.Process{PID: 123, Points: []collectors.Point{{RSS: 1 << 20, Threads: 3}, {CPU: &cpu, RSS: 2 << 20, Threads: 4}}}}
	for _, width := range []int{48, 59, 68, 79, 96} {
		for _, height := range []int{8, 10, 15, 24} {
			v := view{width: width, height: height}
			lines := v.live(r, 10)
			if len(lines) >= height {
				t.Fatalf("height %d, got %d rows", height, len(lines))
			}
			for _, line := range lines {
				if utf8.RuneCountInString(line) > width {
					t.Errorf("overflow at %d: %s", width, line)
				}
			}
			text := strings.Join(lines, "\n")
			for _, want := range []string{"LATENCY", "CPU", "RSS", "THREADS", "12.50%", "2.00 MiB", "2.00 ms", "Ctrl+C"} {
				if !strings.Contains(text, want) {
					t.Errorf("missing %s in %s", want, text)
				}
			}
			if height == 24 && (!strings.Contains(text, "P95") || !strings.Contains(text, "3.00")) {
				t.Error(text)
			}
		}
	}
}
