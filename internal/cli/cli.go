package cli

import (
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"

	"perfkit/internal/collectors"
	"perfkit/internal/runs"
	"perfkit/internal/terminal"
)

var ErrUsage = errors.New("invalid arguments")

const usage = `Usage:
  perfkit init
  perfkit collect api --url URL [--count N] [--interval SECONDS] [--pid PID] [--no-color]
  perfkit report latest [--no-color]
  perfkit help`

func Run(args []string) error {
	if len(args) == 0 && terminal.Interactive() {
		return prompt(os.Stdin, os.Stdout, os.Stderr)
	}
	return dispatch(args)
}

func dispatch(args []string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		fmt.Println(usage)
		return nil
	}
	root := os.Getenv("XDG_STATE_HOME")
	if root == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		root = filepath.Join(home, ".local", "state")
	}
	state, err := filepath.Abs(filepath.Join(root, "perfkit"))
	if err != nil {
		return err
	}

	switch {
	case len(args) == 1 && args[0] == "init":
		if err := os.MkdirAll(filepath.Join(state, "runs"), 0700); err != nil {
			return err
		}
		fmt.Println("State directory:", state)
		return nil
	case (len(args) == 2 || len(args) == 3 && args[2] == "--no-color") && args[0] == "report" && args[1] == "latest":
		result := filepath.Join(state, "latest", "result.json")
		if _, err := os.Stat(result); os.IsNotExist(err) {
			return fmt.Errorf("no completed API checks yet")
		} else if err != nil {
			return err
		}
		r, err := runs.Load(result)
		if err != nil {
			return err
		}
		terminal.Render(r, len(args) == 3)
		return nil
	case len(args) >= 2 && args[0] == "collect" && args[1] == "api":
		fs := flag.NewFlagSet("collect api", flag.ContinueOnError)
		noColor := fs.Bool("no-color", false, "disable color")
		var id int
		fs.Func("pid", "Linux process to monitor", func(value string) error {
			n, e := strconv.Atoi(value)
			if e != nil || n <= 0 {
				return errors.New("expected a positive PID")
			}
			id = n
			return nil
		})
		target := fs.String("url", "", "HTTP or HTTPS URL")
		count := fs.String("count", "1", "positive request count")
		interval := fs.String("interval", "0", "seconds between requests")
		if err := fs.Parse(args[2:]); err == flag.ErrHelp {
			return nil
		} else if err != nil {
			return ErrUsage
		}
		u, err := url.Parse(*target)
		if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || fs.NArg() != 0 {
			return fmt.Errorf("%w: expected --url with an HTTP or HTTPS address and no extra arguments", ErrUsage)
		}
		n, err := strconv.Atoi(*count)
		if err != nil || n < 1 {
			return fmt.Errorf("%w: --count must be a positive integer", ErrUsage)
		}
		delay, err := time.ParseDuration(*interval + "s")
		if err != nil || !regexp.MustCompile("^([0-9]+([.][0-9]+)?|[.][0-9]+)$").MatchString(*interval) {
			return fmt.Errorf("%w: invalid --interval", ErrUsage)
		}
		var proc *collectors.Process
		if id > 0 {
			proc, err = collectors.StartProcess(id)
			if err != nil {
				return fmt.Errorf("cannot monitor PID %d: %w", id, err)
			}
		}
		return collect(state, u, n, delay, proc, *noColor)
	default:
		fmt.Fprintln(os.Stderr, usage)
		return ErrUsage
	}
}
