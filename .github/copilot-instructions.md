# go-repl Copilot Instructions

`go-repl` is a Go REPL CLI — users type Go code interactively in the terminal and see results immediately, similar to Python's REPL.

## Commands

```bash
go build ./...          # Build
go test ./...           # Run all tests
go test ./internal/...  # Run a specific package's tests
go test -run TestName ./internal/executor/  # Run a single test
go vet ./...            # Static analysis
go mod tidy             # Sync go.sum after dependency changes
```

## Architecture

The project is split into three layers that must stay strictly separated:

```
main.go  →  cmd/  →  internal/
```

- **`main.go`** — 1–5 lines only; calls `cmd.Execute()`. Nothing else.
- **`cmd/`** — Cobra command definitions. No business logic; only flag parsing and wiring to `internal/`.
- **`internal/repl/`** — The Bubble Tea TUI (Model-View-Update loop). Owns all terminal I/O and rendering. Launches execution via `tea.Cmd` (async) to avoid blocking the UI.
- **`internal/executor/`** — Takes a REPL session state + new input, constructs a complete Go source file, writes it to `os.TempDir()`, and runs it via `exec.Command("go", "run", ...)`. Returns stdout/stderr.
- **`internal/history/`** — Stores the accumulated session state: imports and top-level declarations that persist across REPL iterations.

### How a REPL iteration works

1. User types a line and presses Enter.
2. Bubble Tea `Update` receives `tea.KeyEnter`, fires a `tea.Cmd` to the executor (non-blocking).
3. Executor merges the new line with session history → builds a temp `.go` file → runs `go run` → returns output.
4. Output is fed back as a `tea.Msg` and rendered by `View`.
5. If execution succeeds, `history` absorbs the new input into session state.

### Parsing logic (executor)

Use `go/parser` + `go/ast` to classify each input line:
- **Declarations** (`var`, `func`, `type`, `const`) → kept in session state for future iterations.
- **Import statements** → accumulated separately; de-duplicated.
- **Expressions/statements** → placed inside `main()`, run once, not persisted.

## Key Conventions

- **Never block in Bubble Tea's `Update` or `View`** — all `exec.Command` calls go through `tea.Cmd` goroutines.
- **Compiler errors are output, not failures** — surface `go run` stderr directly in the REPL as formatted output; don't treat it as an application error.
- **Package names**: short, lowercase, no underscores (`repl`, `executor`, `history`). Directory name must match package name.
- **Error wrapping**: `fmt.Errorf("context: %w", err)` — never `panic` in library code.
- **Table-driven tests** for the executor; use `teatest` for Bubble Tea component tests.
- **`go mod tidy`** before every commit.

## Module

```
module github.com/TychoA/go-repl
```

## Dependencies

| Package | Role |
|---------|------|
| `github.com/spf13/cobra` | CLI command structure |
| `github.com/charmbracelet/bubbletea` | TUI event loop (MVU pattern) |
| `github.com/charmbracelet/bubbles` | `textinput` for the prompt |
| `github.com/charmbracelet/lipgloss` | Terminal styling |

See `docs/standards.md` for full rationale and references.
