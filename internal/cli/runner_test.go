package cli

import (
	"testing"

	"github.com/ookioy/github-user-activity/internal/github"
)

func TestCapitalize(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"capitalized word", "Hello", "Hello"},
		{"lowercase word", "hello", "Hello"},
		{"starts with digit", "1234hello", "1234hello"},
		{"single letter", "h", "H"},
		{"empty string", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := capitalize(tt.in)
			if result != tt.want {
				t.Errorf("got %q, want %q", result, tt.want)
			}
		})
	}
}

func TestDescribe(t *testing.T) {
	tests := []struct {
		name string
		in   github.Event
		want string
	}{
		{name: "PushEvent", in: github.Event{Type: "PushEvent", Repo: github.Repo{Name: "RepoName"}}, want: "Pushed to RepoName"},
		{name: "CreateRepository", in: github.Event{Type: "CreateEvent", Repo: github.Repo{Name: "RepoName"}, Payload: github.Payload{RefType: "repository"}}, want: "Created repository RepoName"},
		{name: "CreateBranch", in: github.Event{Type: "CreateEvent", Repo: github.Repo{Name: "RepoName"}, Payload: github.Payload{RefType: "branch", Ref: "BranchName"}}, want: "Created branch BranchName in RepoName"},
		{name: "CreateTag", in: github.Event{Type: "CreateEvent", Repo: github.Repo{Name: "RepoName"}, Payload: github.Payload{RefType: "tag", Ref: "TagName"}}, want: "Created tag TagName in RepoName"},
		{name: "PullRequestEvent", in: github.Event{Type: "PullRequestEvent", Repo: github.Repo{Name: "RepoName"}, Payload: github.Payload{Action: "opened", Number: 1}}, want: "Opened pull request #1 in RepoName"},
		{name: "ForkEvent", in: github.Event{Type: "ForkEvent", Payload: github.Payload{Forkee: github.Forkee{FullName: "ForkRepoName"}}}, want: "Forked ForkRepoName"},
		{name: "default", in: github.Event{Type: "TypeEvent", Repo: github.Repo{Name: "RepoName"}}, want: "TypeEvent in RepoName"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := describe(tt.in)
			if result != tt.want {
				t.Errorf("got %q, want %q", result, tt.want)
			}
		})
	}
}
