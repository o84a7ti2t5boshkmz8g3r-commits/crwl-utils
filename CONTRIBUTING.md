# Contributing

crwl is the command-line tool for crwl.sh. This repo is the CLI itself:
argument parsing, terminal rendering, and exit codes.

Good contributions: output formatting, new flags, shell completions, packaging,
clearer errors, and accessibility of the terminal output.

## Ground rules

- No third-party dependencies. The standard library only. CI fails on any new
  module in `go list -m all`. If you think you need one, open an issue first.
- `gofmt` clean, `go vet` clean.
- Every behaviour change lands with a test. Tests are hermetic: they use
  `httptest` servers, never the live internet.

## Running locally

```
go test -race ./...
go vet ./...
gofmt -l .                 # should print nothing
go run ./cmd/crwl example.com
```

## Commits and PRs

- One focused change per PR.
- Comments explain why, not what.
