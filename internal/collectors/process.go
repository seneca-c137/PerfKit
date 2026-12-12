package collectors

import (
	"encoding/binary"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Linux reports process CPU time in clock ticks, including all threads.
func clockTicks() float64 {
	data, _ := os.ReadFile("/proc/self/auxv")
	word := strconv.IntSize / 8
	read := func(b []byte) uint64 {
		if word == 4 {
			return uint64(binary.NativeEndian.Uint32(b))
		}
		return binary.NativeEndian.Uint64(b)
	}
	for len(data) >= 2*word {
		if read(data) == 17 {
			return float64(read(data[word:]))
		} // AT_CLKTCK
		data = data[2*word:]
	}
	return 0
}

type Point struct {
	At      time.Time `json:"at"`
	RSS     int64     `json:"rss_bytes"`
	Threads int       `json:"threads"`
	Ticks   uint64    `json:"cpu_ticks"`
	CPU     *float64  `json:"cpu_percent"`
}

type Process struct {
	PID     int     `json:"pid"`
	Start   string  `json:"start_ticks"`
	Hz      float64 `json:"ticks_per_second"`
	Points  []Point `json:"samples"`
	Warning string  `json:"warning,omitempty"`
}

func (p *Process) sample() error {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", p.PID))
	if err != nil {
		return err
	}
	// comm may contain spaces and parentheses. Index zero is stat field 3.
	i := strings.LastIndexByte(string(data), ')')
	f := strings.Fields(string(data[i+1:]))
	if i < 0 || len(f) < 22 {
		return fmt.Errorf("invalid process counters")
	}
	if f[0] == "Z" || f[0] == "X" {
		return fmt.Errorf("process exited")
	}
	if p.Start != "" && p.Start != f[19] {
		return fmt.Errorf("PID was reused")
	}
	p.Start = f[19]
	user, e1 := strconv.ParseUint(f[11], 10, 64)
	system, e2 := strconv.ParseUint(f[12], 10, 64)
	rss, e3 := strconv.ParseInt(f[21], 10, 64)
	threads, e4 := strconv.Atoi(f[17])
	if e1 != nil || e2 != nil || e3 != nil || e4 != nil {
		return fmt.Errorf("invalid process counters")
	}
	x := Point{At: time.Now(), RSS: rss * int64(os.Getpagesize()), Ticks: user + system, Threads: threads}
	if n := len(p.Points); n > 0 {
		prev := p.Points[n-1]
		dt := x.At.Sub(prev.At).Seconds()
		if dt < 0.1 {
			return nil
		} // Avoid interpreting sub-tick noise as a peak.
		if x.Ticks < prev.Ticks {
			return fmt.Errorf("process counters reset")
		}
		if p.Hz > 0 {
			cpu := 100 * float64(x.Ticks-prev.Ticks) / p.Hz / dt
			x.CPU = &cpu
		}
	}
	p.Points = append(p.Points, x)
	return nil
}

func (p *Process) Poll() {
	if p != nil && p.Warning == "" {
		if err := p.sample(); err != nil {
			p.Warning = err.Error()
			if os.IsNotExist(err) {
				p.Warning = "process exited or became unavailable"
			}
		}
	}
}

func StartProcess(pid int) (*Process, error) {
	p := &Process{PID: pid, Hz: clockTicks()}
	if err := p.sample(); err != nil {
		return nil, err
	}
	return p, nil
}
