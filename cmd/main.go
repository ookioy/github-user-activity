package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"

	"github.com/ookioy/github-user-activity/internal/cli"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		if errors.Is(err, cli.ErrWrongArgsNumber) {
			cli.Help()
		}
		os.Exit(1)
	}
}

func run() error {
	runner, err := cli.NewRunner(os.Args)
	if err != nil {
		return fmt.Errorf("initializing runner: %w\n", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if err = runner.Run(ctx); err != nil {
		return fmt.Errorf("run runner: %w\n", err)
	}

	return nil
}
