package cli

import "fmt"

type Runner struct {
	nickname string
}

func NewRunner(args []string) (*Runner, error) {
	if len(args) != 2 {
		return nil, fmt.Errorf("arguments less or more than 2.")
	}
	runner := Runner{nickname: args[1]}

	return &runner, nil
}

func Help() {
	fmt.Println("usage: gua <nickname>")
}

func (r *Runner) Run() error {
	return nil
}
