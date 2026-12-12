package runs

import (
	"fmt"
	"sort"

	"perfkit/internal/collectors"
)

type Result struct {
	ID          string                       `json:"run_id,omitempty"`
	Duration    float64                      `json:"duration_seconds,omitempty"`
	Process     *collectors.Process          `json:"process,omitempty"`
	Interrupted bool                         `json:"interrupted,omitempty"`
	Version     int                          `json:"schema_version"`
	URL         string                       `json:"url"`
	Count       int                          `json:"sample_count"`
	Success     int                          `json:"successful_samples"`
	Failed      int                          `json:"failed_samples"`
	Stats       map[string]collectors.Fields `json:"statistics"`
	Samples     []collectors.Fields          `json:"samples"`
}

func Stats(samples []collectors.Fields, key string) collectors.Fields {
	var values []float64
	sum := 0.0
	for _, s := range samples {
		if v, ok := s[key].(float64); ok {
			values = append(values, v)
			sum += v
		}
	}
	sort.Float64s(values)
	n := len(values)
	out := collectors.Fields{"samples": n, "min_ms": nil, "average_ms": nil, "p50_ms": nil, "p95_ms": nil, "p99_ms": nil, "max_ms": nil}
	if n > 0 {
		out["min_ms"], out["average_ms"], out["max_ms"] = values[0], sum/float64(n), values[n-1]
		for _, p := range []int{50, 95, 99} {
			out[fmt.Sprintf("p%d_ms", p)] = values[(n*p-1)/100]
		}
	}
	return out
}
