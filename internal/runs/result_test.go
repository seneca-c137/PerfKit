package runs

import (
	"testing"

	"perfkit/internal/collectors"
)

func TestStatistics(t *testing.T) {
	s := Stats([]collectors.Fields{{"x": 4.0}, {"x": nil}, {"x": 0.0}}, "x")
	if s["samples"] != 2 || s["average_ms"] != 2.0 || s["p50_ms"] != 0.0 || s["p95_ms"] != 4.0 {
		t.Fatal(s)
	}
}
