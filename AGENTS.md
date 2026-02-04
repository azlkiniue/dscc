**Repository Guidelines**

- Purpose: this repository implements `docker-stale-container-cleaner` (dscc). Primary entry is `cmd/dscc`.
- Audience: agentic coding agents automating work (format, build, test, fix, and extend).

**Build / Lint / Test Commands**

- Build the CLI (local):

```bash
# produce an executable in the current directory
go build -o dscc ./cmd/dscc
```

- Build for development (module-aware):

```bash
go build ./...
```

- Run the full test suite:

```bash
go test ./... -v
```

- Run a single package's tests (example `internal/stale`):

```bash
go test ./internal/stale -v
```

- Run a single test function by name (recommended: anchor the regex):

```bash
# run TestMyThing in package internal/stale
go test ./internal/stale -run '^TestMyThing$' -v

# run across packages (searches all packages for matching test names)
go test ./... -run '^TestMyThing$' -v
```

- Useful test flags:

```bash
# show race detector failures (useful for concurrency code)
go test -race ./... -v

# generate coverage profile
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

- Formatting & basic vetting:

```bash
# format files (gofmt)
gofmt -s -w .

# add/clean imports (goimports recommended)
go install golang.org/x/tools/cmd/goimports@latest
goimports -w .

# vet static problems
go vet ./...
```

- Linting (recommended — may need install):

```bash
# golangci-lint (fast aggregator for many linters)
curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(go env GOPATH)/bin v1.59.0
golangci-lint run ./...

# staticcheck (recommended for modern Go checks)
go install honnef.co/go/tools/cmd/staticcheck@latest
staticcheck ./...
```

**Developer workflow (quick)**

1. Run `gofmt -s -w .` and `goimports -w .` to keep files formatted and imports tidy.
2. Run `go vet ./...` and `golangci-lint run ./...` (if available) before opening a PR.
3. Run `go test ./... -v` and optionally `go test -race ./...` locally.

**Code Style & Conventions**

- General formatting:
  - Always use `gofmt` (or `gofumpt` if the team adopts it) for formatting. Agents must apply `gofmt -s -w` before committing changes.
  - Use `goimports` to automatically group and remove unused imports.

- Imports ordering and grouping:
  - Group imports in three blocks separated by a blank line: standard library, external modules, internal packages.
  - Prefer importing exact packages; avoid large wildcard-like packages.

- Naming conventions:
  - Exported identifiers: PascalCase (e.g., `Client`, `NewDockerClient`).
  - Unexported identifiers: camelCase (e.g., `clientID`, `staleChecker`).
  - Interfaces: name based on behavior, prefer `-er` suffix when meaningful (e.g., `Reader`, `Cleaner`). Use descriptive names for multi-method interfaces (e.g., `DockerClient` vs `Client` where clarity matters).
  - Constants: CamelCase or ALL_CAPS_WITH_UNDERSCORE is discouraged; prefer CamelCase for exported constants.

- Types and interfaces:
  - Keep interfaces small and focused. Prefer defining interfaces at the consumer side (composition over global interface definitions).
  - Use type aliases or new types sparingly; prefer explicit domain types in `pkg` when they add clarity (see `pkg/types.go`).

- Error handling:
  - Always check and handle errors. Do not ignore returned errors unless the ignore is explicit and commented.
  - Wrap errors with context using `fmt.Errorf("...: %w", err)` to preserve the original error (Go 1.13+ idiom).
  - Consider `errors.Is` / `errors.As` / `errors.Join` (Go 1.20+) for comparisons and combining errors where appropriate.
  - Avoid `panic` in library code. `panic` is acceptable only in `main` for unrecoverable startup failures or in tests where a failure should abort the test.

- Logging and output:
  - For CLI UX prefer returning structured data to the calling context; printing should happen in `cmd/` (entrypoint) code.
  - Use the standard `log` package for simple logging; for structured logging, add a dependency and keep it consistent across the repo.

- Concurrency:
  - Prefer `context.Context` for cancellation/timeouts in exported functions that perform I/O or long-running operations.
  - Close resources in `defer` immediately after creation (e.g., `f, err := os.Open(...); if err != nil {return err}; defer f.Close()`).
  - Tests that exercise concurrency should use race detector (`go test -race`).

- Tests:
  - Use table-driven tests and `t.Run` subtests where it clarifies cases.
  - Keep tests hermetic: avoid network/docker calls in unit tests — abstract external dependencies behind interfaces and provide fakes.
  - Put larger integration tests behind build tags (e.g., `// +build integration`) or a separate `integration/` package so they don't run with `go test ./...` by default.
  - Name tests clearly: `Test<Unit>_<Condition>_<Expected>` or use descriptive subtest names inside `t.Run`.

- Files & packaging:
  - package layout: keep commands under `cmd/`, internal packages under `internal/` (private to module), shared types/utilities under `pkg/`.
  - Avoid introducing exported APIs in `internal/` packages — those are intentionally for internal reuse only.

**Commit / PR Guidance for Agents**

- Before creating a commit, run formatting, vet, and tests. Commit message should explain why the change was made (one-line summary + optional short body). Example:

```
fix: avoid nil deref when Docker client is unavailable

Check for nil docker client before listing containers to prevent panic.
```

- Do not commit secrets (.env, credentials). If a secret is accidentally discovered, notify a human rather than committing a removal that rewrites history.

**CI / Integration Notes**

- CI should run `gofmt`/`goimports` check, `go vet`, `golangci-lint run ./...` and `go test ./... -v`.
- Integration tests that require Docker should be gated with an environment variable (e.g., `RUN_INTEGRATION=true go test -tags=integration ./...`).

**Tooling Recommendations**

- formatter: `gofmt` (required). Optionally adopt `gofumpt` for stricter formatting rules.
- import tooling: `goimports` (recommended).
- linters: `golangci-lint`, `staticcheck`.
- test runner: `gotestsum` or plain `go test` for CI-friendly output.

**Repository-specific notes**

- CLI entrypoint: `cmd/dscc/main.go` — main program behavior and user-facing printing should be implemented here.
- Shared types: `pkg/types.go` contains domain types used by multiple packages — extend with care.
- Internal packages: `internal/docker`, `internal/stale`, `internal/tui` — keep public surface minimal and test via their exposed behavior.

**Cursor / Copilot rules**

- I looked for repository-scoped editor rules:
  - No top-level `.cursor/rules/` or `.cursorrules` files were found in the repository root.
  - No `.github/copilot-instructions.md` present in the repository root.
  - The repository does include planning skill docs under `.opencode/skills/planning-with-files/planning-with-files/docs/cursor.md` which reference Cursor setup; these are documentation-only and not active rules in the repo root. See:

  - `.opencode/skills/planning-with-files/planning-with-files/docs/cursor.md`

If you want agent-specific Cursor or Copilot rules, add them at the repo root as:

  - `.cursor/rules/<name>.mdc`  — Cursor rules for the project
  - `.cursorrules`              — additional Cursor shortcuts
  - `.github/copilot-instructions.md` — Copilot behavior guidance

When those files exist, include their instructions verbatim in this AGENTS.md or reference them explicitly so agents can follow IDE-level guardrails.

**If you are an agent performing edits**

- Do:
  - Run `gofmt -s -w .` and `goimports -w .` before proposing changes.
  - Run `go vet ./...` and `go test ./... -v` locally.
  - Keep changes focused and avoid unrelated churn.

- Don't:
  - Don't rewrite commit history or use destructive git operations without explicit human approval.
  - Don't commit secrets or machine-specific files.
