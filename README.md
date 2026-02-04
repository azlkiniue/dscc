# DSCC Ⱆ
## Docker Stale Container Cleaner

CLI tool to find and interactively remove stale (non-running) Docker containers.

dscc lists stopped, exited, or otherwise non-running containers and provides an interactive workflow to review and delete them safely.

See the CLI entrypoint at `cmd/dscc`.

### Quick start

Prerequisites:

- Go 1.25
- Docker

Build locally (creates a `dscc` executable):

```
go build -o dscc ./cmd/dscc
```

Run the CLI (simple example):

```
./dscc --help
# or run the built binary to list and manage stale containers interactively
./dscc
```

### Testing and formatting

Run tests:

```
go test ./... -v
```

Formatting and import management:

```
gofmt -s -w .
goimports -w .
```


### Repository layout

- `cmd/dscc` — CLI entrypoint and user-facing printing
- `internal/docker` — Docker client abstractions and helpers
- `internal/stale` — logic to detect stale containers
- `internal/tui` — terminal UI / interactive flows
- `pkg` — shared types and utilities