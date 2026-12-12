package terminal

import (
	"strings"
	"testing"
)

func TestInlineDashboard(t *testing.T) {
	d := NewDashboard(true)
	if got := d.frame([]string{"LIVE", "progress", "footer"}, 80); got != "LIVE\r\nprogress\r\nfooter" {
		t.Fatalf("first frame %q", got)
	}
	next := d.frame([]string{"updated", "footer"}, 80)
	if next != "\r\033[2K\033[1A\033[2K\033[1A\033[2Kupdated\r\nfooter" {
		t.Fatalf("refresh %q", next)
	}
	if got := d.clear(); got != "\r\033[2K\033[1A\033[2K" {
		t.Fatalf("cleanup %q", got)
	}
	if d.clear() != "" {
		t.Fatal("cleared twice")
	}
}

func TestDashboardWidth(t *testing.T) {
	for _, line := range []string{"████", "\033[38;5;81m████\033[0m"} {
		if got := fitLine(line, 3); got != strings.Replace(line, "████", "███", 1) {
			t.Fatalf("clipped line %q", got)
		}
	}
}
