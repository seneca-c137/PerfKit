package collectors

import (
	"os"
	"strings"
	"testing"
)

func TestProcessIdentity(t *testing.T) {
	p := Process{PID: os.Getpid(), Start: "old"}
	p.Poll()
	if !strings.Contains(p.Warning, "reused") || len(p.Points) != 0 {
		t.Fatal(p)
	}
}
