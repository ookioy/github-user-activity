package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"unicode"

	"github.com/ookioy/github-user-activity/internal/github"
)

const (
	msgHelp       = "usage: github-activity <nickname>"
	msgNoActivity = "no recent activity"
)

type Runner struct {
	nickname string
	client   *github.Client
}

var (
	ErrWrongArgsNumber = errors.New("wrong number of arguments")
)

func NewRunner(args []string) (*Runner, error) {
	if len(args) != 2 {
		return nil, ErrWrongArgsNumber
	}
	runner := Runner{nickname: args[1], client: github.NewClient()}

	return &runner, nil
}

func Help() {
	fmt.Fprintln(os.Stderr, msgHelp)
}

func (r *Runner) Run(ctx context.Context) error {
	events, err := r.client.UserEvents(ctx, r.nickname)
	if err != nil {
		return fmt.Errorf("get user events: %w", err)
	}

	if len(events) == 0 {
		fmt.Println(msgNoActivity)
		return nil
	}

	for _, event := range events {
		switch event.Type {
		case "PushEvent":
			fmt.Printf("- Pushed to %s\n", event.Repo.Name)
		case "CreateEvent":
			if event.Payload.RefType == "repository" {
				fmt.Printf("- Created %s %s\n", event.Payload.RefType, event.Repo.Name)
			} else {
				fmt.Printf("- Created %s %s in %s\n", event.Payload.RefType, event.Payload.Ref, event.Repo.Name)
			}
		case "PullRequestEvent":
			fmt.Printf("- %s pull request #%d in %s\n", capitalize(event.Payload.Action), event.Payload.Number, event.Repo.Name)
		case "ForkEvent":
			fmt.Printf("- Forked %s\n", event.Payload.Forkee.FullName)
		default:
			fmt.Printf("- %s in %s\n", event.Type, event.Repo.Name)
		}
	}

	return nil
}

func capitalize(s string) string {
	if s != "" {
		s = string(unicode.ToUpper(rune(s[0]))) + s[1:]
	}
	return s
}
