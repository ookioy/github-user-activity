# GitHub User Activity

A simple command line interface (CLI) that fetches the recent activity of a GitHub user and displays it in the terminal. It is written in Go and uses only the standard library.

Project page: https://roadmap.sh/projects/github-user-activity

## Requirements

- Go 1.26.8 or newer

## Build

```bash
git clone https://github.com/ookioy/github-user-activity.git
cd github-user-activity
go build -o github-activity ./cmd
```

## Usage

```bash
./github-activity <nickname>
```

Example:

```
$ ./github-activity ookioy
- Pushed to ookioy/github-user-activity (2 times)
- Pushed to ookioy/frontend-labs (5 times)
- Created branch feat/creating-project in ookioy/github-user-activity
- Created branch feat/setting-up-project in ookioy/github-user-activity
- Merged pull request #1 in ookioy/github-user-activity
- Opened pull request #1 in ookioy/github-user-activity
...
```

Repeated events are grouped into one line with a count.

If something goes wrong, the program prints an error and exits with code 1:

```
$ ./github-activity this-user-does-not-exist-12345
error: run runner: get user events: user not found
```

## Tests

```bash
go test ./...
```

## Project structure

```
cmd/              entry point
internal/cli/     arguments and output
internal/github/  GitHub API client
```
