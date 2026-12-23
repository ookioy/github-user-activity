package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"time"
	"unicode"
)

const msgHelp = "usage: github-activity <nickname>"

type Runner struct {
	nickname string
}

type Event struct {
	Type string `json:"type"`
	Repo struct {
		Name string `json:"name"`
	} `json:"repo"`
	CreatedAt time.Time `json:"created_at"`
	Payload   struct {
		Action  string `json:"action"`
		Ref     string `json:"ref"`
		RefType string `json:"ref_type"`
		Forkee  struct {
			FullName string `json:"full_name"`
		} `json:"forkee"`
		Number int `json:"number"`
	} `json:"payload"`
}

var (
	ErrWrongArgsNumber = errors.New("wrong number of arguments")
	ErrUserNotFound    = errors.New("user not found")
)

func NewRunner(args []string) (*Runner, error) {
	if len(args) != 2 {
		return nil, ErrWrongArgsNumber
	}
	runner := Runner{nickname: args[1]}

	return &runner, nil
}

func Help() {
	fmt.Fprintln(os.Stderr, msgHelp)
}

func (r *Runner) Run() error {
	u := "https://api.github.com/users/" + url.PathEscape(r.nickname) + "/events"
	client := &http.Client{Timeout: 10 * time.Second}
	ctx := context.Background()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		// continue
	case http.StatusNotFound:
		return ErrUserNotFound
	default:
		return fmt.Errorf("unexpected status: %s", resp.Status)
	}

	var events []Event
	if err = json.NewDecoder(resp.Body).Decode(&events); err != nil {
		return fmt.Errorf("decode events: %w", err)
	}

	if len(events) == 0 {
		fmt.Println("no recent activity")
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
