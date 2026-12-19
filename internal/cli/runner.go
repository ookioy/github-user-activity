package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"
)

const msgHelp = "usage: github-activity <nickname>"

type Runner struct {
	nickname string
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

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response body: %w", err)
	}
	fmt.Printf("received %d bytes\n", len(body))

	return nil
}
