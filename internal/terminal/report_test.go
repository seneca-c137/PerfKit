package terminal

import (
	"strings"
	"testing"

	"perfkit/internal/collectors"
	"perfkit/internal/runs"
)

func TestReportWidths(t *testing.T) {
	r := runs.Result{ID: "example-id", Count: 2, Process: &collectors.Process{PID: 123, Points: []collectors.Point{{RSS: 1048576}}}}
	for _, width := range []int{52, 84} {
		v := view{width: width}
		v.summary(r)
		for _, label := range []string{"LATENCY", "TIME BREAKDOWN", "PID", "CPU", "RSS", "Threads", "Avg", "Peak", "FINDINGS", "NEXT STEPS", r.ID} {
			if !strings.Contains(v.String(), label) {
				t.Errorf("missing %s", label)
			}
		}
		if strings.Contains(v.String(), "\033") {
			t.Fatal("unexpected escape code")
		}
	}
}

func TestPartialReport(t *testing.T) {
	v := view{width: 80}
	v.summary(runs.Result{Interrupted: true, Process: &collectors.Process{Points: []collectors.Point{{RSS: 1048576}}, Warning: "process exited"}})
	if !strings.Contains(v.String(), "INTERRUPTED") || !strings.Contains(v.String(), "process exited") || strings.Contains(v.String(), "NaN") {
		t.Fatal(v.String())
	}
}

func TestPhaseShares(t *testing.T) {
	v := view{width: 80}
	name, share := v.phases(runs.Result{Count: 2, Samples: []collectors.Fields{
		{"total_ms": 10.0, "server_ms": 8.0, "first_byte_ms": 9.0},
		{"total_ms": 10.0},
	}})
	if name != "Response wait" || share != 40 || !strings.Contains(v.String(), "60.0%") {
		t.Fatal(v.String())
	}
}
