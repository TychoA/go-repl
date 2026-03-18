# go-repl: Standards & Best Practices

This document captures the industry standards and best practices chosen for the `go-repl` project.

---

## Project Layout

Following [golang-standards/project-layout](https://github.com/golang-standards/project-layout) and Go's [official module layout guide](https://go.dev/doc/modules/layout):

```
go-repl/
├── cmd/
│   ├── root.go        # Root Cobra command; entry into the REPL
│   └── version.go     # `version` subcommand
├── internal/
│   ├── repl/          # REPL loop logic (read, eval, print)
│   ├── executor/      # Wraps user input and runs it via `go run`
│   └── history/       # Command history management
├── main.go            # Minimal — calls cmd.Execute()
├── go.mod
├── go.sum
├── docs/
│   └── standards.md   # This file
└── README.md
```

**Rules:**
- `cmd/` holds Cobra commands — no business logic here.
- `internal/` is Go-enforced private: cannot be imported by external modules.
- `main.go` must stay minimal (1–5 lines); all logic delegates to `cmd`.
- No `pkg/` directory unless there is reusable public library code.

---

## CLI Framework: Cobra

[Cobra](https://cobra.dev/) is the industry standard for Go CLI apps, used by Kubernetes, Docker, Helm, and the GitHub CLI.

```
go get github.com/spf13/cobra
```

**Conventions:**
- One file per command in `cmd/` (e.g., `root.go`, `version.go`).
- Persistent/global flags (e.g., `--verbose`) belong on the root command.
- Subcommand-specific flags belong only with their handler.
- Always provide short and long descriptions; add `Example` fields.

```go
// main.go
package main

import "github.com/TychoA/go-repl/cmd"

func main() {
    cmd.Execute()
}
```

---

## Interactive TUI / REPL Input: Bubble Tea

[Bubble Tea](https://github.com/charmbracelet/bubbletea) by Charmbracelet is the modern standard for interactive terminal UIs in Go. It follows the **Model-View-Update (MVU)** pattern from the Elm Architecture.

```
go get github.com/charmbracelet/bubbletea
go get github.com/charmbracelet/bubbles
go get github.com/charmbracelet/lipgloss
```

**Why Bubble Tea over raw readline:**
- Clean separation of state (Model), events (Update), and rendering (View).
- Built-in terminal state management and cleanup on exit.
- `bubbles/textinput` provides readline-like editing out of the box.
- Testable via `teatest`.

**MVU Pattern:**

```go
type model struct {
    history []entry   // past inputs and outputs
    input   textinput.Model
}

func (m model) Init() tea.Cmd          { return textinput.Blink }
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) { /* handle keys */ }
func (m model) View() string           { /* render prompt + history */ }
```

**Key rules:**
- Never block in `Update` or `View`; offload slow work (e.g., `go run`) to `tea.Cmd` goroutines.
- Restore terminal state on exit — Bubble Tea handles this automatically.
- Use `tea.LogToFile()` during development for debugging.

---

## Go Code Execution

The executor wraps user input into a complete Go program, writes it to a temp file, and runs it.

**Strategy:**
1. Maintain session state: accumulated `import` statements and top-level declarations.
2. On each REPL line, wrap the session + new input into a `main()` function.
3. Write to `os.TempDir()`, run with `exec.Command("go", "run", file)`, capture stdout/stderr.
4. On success, merge the new input into session state.

**Parsing assistance:**
- Use `go/parser` + `go/ast` to distinguish declarations (kept in state) from expressions/statements (run once).
- Auto-insert `"fmt"` and other common imports as needed.

---

## Module & Package Naming

```
module github.com/TychoA/go-repl
```

**Rules (from [Effective Go](https://go.dev/doc/effective_go#package-names)):**
- Package names: short, lowercase, no underscores, no camelCase.
  - Good: `repl`, `executor`, `history`
  - Bad: `replEngine`, `go_executor`, `History`
- Directory name and package name must match.
- One directory = one package.
- Avoid prefixing with `go`, `golang`, or the project name.

---

## Dependency Management

- Use **Go Modules** (`go.mod` / `go.sum`) — the official standard since Go 1.11, required since Go 1.16.
- Pin exact versions; never use `replace` directives in production.
- Run `go mod tidy` before commits to keep `go.sum` clean.

---

## Testing

- **Table-driven tests** — Go community standard; keeps test cases data-driven and readable.
- **`teatest`** (`github.com/charmbracelet/x/exp/teatest`) for Bubble Tea component integration tests.
- Test the executor in isolation: inject a mock `exec.Cmd` or write golden-file tests.
- Aim for tests in `internal/` packages (same package, `_test.go` suffix).

```go
func TestExecutor(t *testing.T) {
    tests := []struct {
        name   string
        input  string
        want   string
    }{
        {"println", `fmt.Println("hello")`, "hello\n"},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) { /* ... */ })
    }
}
```

---

## Error Handling

- Return errors explicitly; never panic in library code.
- Use `fmt.Errorf("context: %w", err)` for wrapping.
- Surface compiler errors from `go run` directly in the REPL output — this is helpful UX, not a failure.

---

## Tooling

| Tool | Purpose |
|------|---------|
| `go vet` | Static analysis (built-in) |
| `golangci-lint` | Lint aggregator (community standard) |
| `cobra-cli` | Scaffold Cobra commands |
| `go test ./...` | Run all tests |
| `go mod tidy` | Clean up dependencies |

---

## References

- [Effective Go](https://go.dev/doc/effective_go)
- [Go Module Layout](https://go.dev/doc/modules/layout)
- [golang-standards/project-layout](https://github.com/golang-standards/project-layout)
- [Cobra documentation](https://cobra.dev/)
- [Bubble Tea GitHub](https://github.com/charmbracelet/bubbletea)
- [Tips for building Bubble Tea programs](https://leg100.github.io/en/posts/building-bubbletea-programs/)
