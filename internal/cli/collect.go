package cli

import (
	"context"
	"net/url"
	"os"
	"os/signal"
	"time"

	"perfkit/internal/collectors"
	"perfkit/internal/runs"
	"perfkit/internal/terminal"
)

func collect(state string, u *url.URL, n int, delay time.Duration, proc *collectors.Process, noColor bool) error {
	writer, err := runs.NewWriter(state)
	if err != nil {
		return err
	}
	r := runs.Result{Version: 3, ID: writer.ID(), URL: collectors.Sanitized(u), Process: proc, Stats: map[string]collectors.Fields{}}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	start := time.Now()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	screen := terminal.NewDashboard(noColor)
	defer screen.Close()
	refresh := func() { r.Duration = time.Since(start).Seconds(); screen.Draw(r, n) }
	refresh()
	samples := make(chan collectors.Fields)
	go func() {
		for i := 0; i < n; i++ {
			if i > 0 && delay > 0 {
				select {
				case <-ctx.Done():
					return
				case <-time.After(delay):
				}
			}
			s := collectors.Measure(ctx, u, i+1)
			select {
			case samples <- s:
			case <-ctx.Done():
				return
			}
		}
	}()
loop:
	for r.Count < n {
		select {
		case <-ctx.Done():
			r.Interrupted = true
			break loop
		case <-ticker.C:
			proc.Poll()
			refresh()
		case s := <-samples:
			if ctx.Err() != nil {
				r.Interrupted = true
				break loop
			}
			r.Count++
			if err := writer.Append(r.Count, s); err != nil {
				writer.Close()
				return err
			}
			r.Samples = append(r.Samples, s)
			if s["outcome"] == "Success" {
				r.Success++
			} else {
				r.Failed++
			}
		}
	}
	r.Duration = time.Since(start).Seconds()
	proc.Poll()
	screen.Close()
	if err = writer.Close(); err != nil {
		return err
	}
	for _, key := range []string{"total_ms", "first_byte_ms", "server_ms", "download_ms"} {
		r.Stats[key] = runs.Stats(r.Samples, key)
	}
	if err := writer.Publish(r); err != nil {
		return err
	}
	terminal.Render(r, noColor)
	if r.Interrupted {
		return context.Canceled
	}
	return nil
}
