package cli

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"perfkit/internal/terminal"
)

func prompt(in io.Reader, out, errs io.Writer) error {
	fmt.Fprint(out, terminal.Banner())
	lines := bufio.NewScanner(in)
	for {
		fmt.Fprint(out, "[perfkit]> ")
		if !lines.Scan() {
			fmt.Fprintln(out)
			return lines.Err()
		}
		args := strings.Fields(lines.Text())
		if len(args) == 0 {
			continue
		}
		if len(args) == 1 && (args[0] == "exit" || args[0] == "quit") {
			return nil
		}
		if err := dispatch(args); err != nil {
			fmt.Fprintln(errs, err)
		}
	}
}
