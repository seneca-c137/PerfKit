package cli

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"perfkit/internal/runs"
)

func TestCLI(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", root)
	t.Setenv("PATH", "")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/missing" {
			http.NotFound(w, r)
			return
		}
		if r.URL.Path == "/redirect" {
			http.Redirect(w, r, "/", 302)
			return
		}
		w.Write([]byte("ok"))
	}))
	defer server.Close()
	if err := Run([]string{"init"}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range [][2]string{{"/?key=secret", "Success"}, {"/missing", "HTTP error"}, {"/redirect", "Redirect"}, {"/closed", "Transport failure"}} {
		if tc[0] == "/closed" {
			server.Close()
		}
		if err := Run([]string{"collect", "api", "--url", server.URL + tc[0], "--count", "2", "--interval", "0"}); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(filepath.Join(root, "perfkit", "latest", "result.json"))
		if err != nil {
			t.Fatal(err)
		}
		var r runs.Result
		if json.Unmarshal(b, &r) != nil || len(r.Samples) != 2 || r.Samples[0]["outcome"] != tc[1] || strings.Contains(string(b), "secret") {
			t.Fatalf("unexpected result %s", b)
		}
		if err := Run([]string{"report", "latest"}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestProcessReport(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", root)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		time.Sleep(130 * time.Millisecond)
		w.WriteHeader(200)
	}))
	defer srv.Close()
	if err := Run([]string{"init"}); err != nil {
		t.Fatal(err)
	}
	if err := Run([]string{"collect", "api", "--url", srv.URL, "--pid", strconv.Itoa(os.Getpid()), "--count", "2"}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "perfkit", "latest", "result.json"))
	if err != nil {
		t.Fatal(err)
	}
	var r runs.Result
	if err = json.Unmarshal(data, &r); err != nil {
		t.Fatal(err)
	}
	if r.Success != 2 || r.Duration < 0.25 || r.Process == nil || len(r.Process.Points) < 2 || r.Process.Points[1].CPU == nil || r.Process.Points[0].RSS <= 0 {
		t.Fatalf("unexpected result %s", data)
	}
}
