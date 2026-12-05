package main

import (
	"fmt"
	"os"

	"github.com/ookioy/github-user-activity/internal/cli"
)

func main() {
	fmt.Println("Program started.")

	runner, err := cli.NewRunner(os.Args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "initializing runner: %v\n", err)
		cli.Help()
		os.Exit(1)
	}

	if err = runner.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "run runner: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Program successfully ended!")
}
