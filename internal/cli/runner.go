package cli

import (
	"errors"
	"fmt"
	"os"
)

const msgHelp = "usage: github-activity <nickname>"

type Runner struct {
	nickname string
}

var ErrWrongArgsNumber = errors.New("wrong number of arguments")

func NewRunner(args []string) (*Runner, error) {
	if len(args) != 2 {
		return nil, ErrWrongArgsNumber
	}
	runner := Runner{nickname: args[1]}

	return &runner, nil
}

func Help() {
	fmt.Fprint(os.Stderr, msgHelp)
}

func (r *Runner) Run() error {
	return nil
}
