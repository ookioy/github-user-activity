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

	counts := make(map[string]int)
	var order []string
	for _, event := range events {
		text := describe(event)
		if counts[text] == 0 {
			order = append(order, text)
		}
		counts[text]++
	}
	for _, text := range order {
		if counts[text] == 1 {
			fmt.Printf("- %s\n", text)
		} else {
			fmt.Printf("- %s (%d times)\n", text, counts[text])
		}
	}

	return nil
}

func describe(event github.Event) string {
	switch event.Type {
	case "PushEvent":
		return fmt.Sprintf("Pushed to %s", event.Repo.Name)
	case "CreateEvent":
		if event.Payload.RefType == "repository" {
			return fmt.Sprintf("Created %s %s", event.Payload.RefType, event.Repo.Name)
		} else {
			return fmt.Sprintf("Created %s %s in %s", event.Payload.RefType, event.Payload.Ref, event.Repo.Name)
		}
	case "PullRequestEvent":
		return fmt.Sprintf("%s pull request #%d in %s", capitalize(event.Payload.Action), event.Payload.Number, event.Repo.Name)
	case "ForkEvent":
		return fmt.Sprintf("Forked %s", event.Payload.Forkee.FullName)
	default:
		return fmt.Sprintf("%s in %s", event.Type, event.Repo.Name)
	}
}

func capitalize(s string) string {
	if s != "" {
		s = string(unicode.ToUpper(rune(s[0]))) + s[1:]
	}
	return s
}
