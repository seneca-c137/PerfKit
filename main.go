package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"perfkit/internal/cli"
)

func main() {
	if err := cli.Run(os.Args[1:]); err != nil {
		if errors.Is(err, context.Canceled) {
			os.Exit(130)
		}
		fmt.Fprintln(os.Stderr, err)
		if err == cli.ErrUsage {
			os.Exit(2)
		}
		os.Exit(1)
	}
}
