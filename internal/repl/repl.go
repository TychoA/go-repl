// Package repl implements the interactive REPL using the Bubble Tea MVU pattern.
package repl

import (
"fmt"
"strings"

"github.com/charmbracelet/bubbles/textinput"
tea "github.com/charmbracelet/bubbletea"
"github.com/charmbracelet/lipgloss"
"github.com/tatsma/go-repl/internal/executor"
"github.com/tatsma/go-repl/internal/history"
)

// Styles
var (
promptStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("39")).Bold(true)
outputStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
errorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
commentStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
headerStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("39")).Bold(true)
)

// execResult is the message sent back to the model after async execution.
type execResult struct {
input  string
result executor.Result
err    error
}

// Model is the Bubble Tea model for the REPL.
type Model struct {
input      textinput.Model
session    *history.Session
running    bool
quitting   bool
width      int
historyPos int    // -1 = at live prompt; 0 = most recent entry; n = n entries back
savedInput string // preserves in-progress input while browsing history

// Block mode: accumulates lines until braces balance back to zero.
blockLines []string
blockDepth int
}

// New creates an initialized REPL model.
func New() Model {
ti := textinput.New()
ti.Placeholder = `fmt.Println("hello")`
ti.Focus()
ti.CharLimit = 0

return Model{
input:      ti,
session:    history.New(),
historyPos: -1,
}
}

// Init satisfies tea.Model; starts the cursor blink.
func (m Model) Init() tea.Cmd {
return textinput.Blink
}

// Update handles all incoming messages.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
switch msg := msg.(type) {
case tea.WindowSizeMsg:
m.width = msg.Width
return m, nil

case tea.KeyMsg:
switch msg.Type {
case tea.KeyCtrlC:
m.quitting = true
return m, tea.Quit

case tea.KeyEsc:
if m.blockDepth > 0 {
// Cancel block mode, return to empty prompt.
m.blockLines = nil
m.blockDepth = 0
m.input.Reset()
return m, nil
}
m.quitting = true
return m, tea.Quit

case tea.KeyUp:
if m.blockDepth > 0 || m.running {
break
}
entries := m.session.Entries()
if len(entries) == 0 {
break
}
if m.historyPos == -1 {
m.savedInput = m.input.Value()
}
if m.historyPos < len(entries)-1 {
m.historyPos++
m.input.SetValue(entries[len(entries)-1-m.historyPos].Input)
m.input.CursorEnd()
}
return m, nil

case tea.KeyDown:
if m.blockDepth > 0 || m.historyPos == -1 || m.running {
break
}
m.historyPos--
if m.historyPos == -1 {
m.input.SetValue(m.savedInput)
} else {
entries := m.session.Entries()
m.input.SetValue(entries[len(entries)-1-m.historyPos].Input)
}
m.input.CursorEnd()
return m, nil

case tea.KeyEnter:
line := strings.TrimSpace(m.input.Value())
m.input.Reset()
m.historyPos = -1
m.savedInput = ""

if line == "" && m.blockDepth == 0 {
return m, nil
}

// Accumulate lines in block mode; submit when braces balance.
delta := netBraces(line)
if m.blockDepth > 0 || delta > 0 {
m.blockLines = append(m.blockLines, line)
m.blockDepth += delta
if m.blockDepth <= 0 {
m.blockDepth = 0
full := strings.Join(m.blockLines, "\n")
m.blockLines = nil
return m.processInput(full)
}
return m, nil
}

return m.processInput(line)
}

case execResult:
m.running = false
if msg.err != nil {
m.session.AddEntry(msg.input, fmt.Sprintf("error: %v", msg.err), true)
return m, nil
}
if !msg.result.IsErr {
m.session.AbsorbStatement(msg.input)
}
output := strings.TrimRight(msg.result.Output, "\n")
m.session.AddEntry(msg.input, output, msg.result.IsErr)
return m, nil
}

var cmd tea.Cmd
m.input, cmd = m.input.Update(msg)
return m, cmd
}

// processInput routes a complete (single or multi-line) input to the right handler.
func (m Model) processInput(input string) (tea.Model, tea.Cmd) {
if cmd, ok := m.handleCommand(input); ok {
return m, cmd
}

switch history.Classify(input) {
case history.KindImport, history.KindDeclaration:
m.session.Absorb(input)
m.session.AddEntry(input, "", false)
return m, nil
}

m.running = true
sess := m.session
return m, func() tea.Msg {
result, err := executor.Run(sess, input)
return execResult{input: input, result: result, err: err}
}
}

// handleCommand processes built-in REPL meta-commands (:reset, :help, :quit).
func (m *Model) handleCommand(input string) (tea.Cmd, bool) {
switch input {
case ":quit", ":q":
m.quitting = true
return tea.Quit, true
case ":reset":
m.session.Reset()
m.blockLines = nil
m.blockDepth = 0
m.session.AddEntry(":reset", "session cleared", false)
return nil, true
case ":help":
help := ":reset  clear session state\n:quit   exit go-repl\n:help   show this message"
m.session.AddEntry(":help", help, false)
return nil, true
}
return nil, false
}

// View renders the current state as a string.
func (m Model) View() string {
if m.quitting {
return commentStyle.Render("goodbye 👋") + "\n"
}

var b strings.Builder

b.WriteString(headerStyle.Render("go-repl"))
b.WriteString(commentStyle.Render("  type Go code, :help for commands, Ctrl+C to exit"))
b.WriteString("\n\n")

for _, entry := range m.session.Entries() {
b.WriteString(promptStyle.Render(">> "))
b.WriteString(entry.Input)
b.WriteString("\n")
if entry.Output != "" {
if entry.IsErr {
b.WriteString(errorStyle.Render(entry.Output))
} else {
b.WriteString(outputStyle.Render(entry.Output))
}
b.WriteString("\n")
}
}

// Render accumulated block lines above the active prompt so the user can see
// what they've already typed. Lines starting with } display at depth-1 so the
// closing brace aligns with its opening block (smart-indent).
if len(m.blockLines) > 0 {
depth := 0
for _, line := range m.blockLines {
displayDepth := depth
if strings.HasPrefix(strings.TrimSpace(line), "}") && depth > 0 {
displayDepth = depth - 1
}
b.WriteString(blockPrompt(displayDepth))
b.WriteString(commentStyle.Render(line))
b.WriteString("\n")
depth += netBraces(line)
if depth < 0 {
depth = 0
}
}
}

if m.running {
b.WriteString(commentStyle.Render("running...") + "\n")
} else {
b.WriteString(blockPrompt(m.blockDepth))
b.WriteString(m.input.View())
}

return b.String()
}

// netBraces returns the net change in brace depth for a single line of Go code.
// It ignores braces inside string literals and rune literals.
func netBraces(line string) int {
n := 0
inStr := false
var strChar byte
for i := 0; i < len(line); i++ {
ch := line[i]
if inStr {
// Escaped character — skip next byte.
if ch == '\\' {
i++
continue
}
if ch == strChar {
inStr = false
}
continue
}
// Raw string literals span multiple lines; track with a flag would need
// model-level state — for now treat backtick as a toggled string delimiter.
switch ch {
case '"', '\'', '`':
inStr = true
strChar = ch
case '{':
n++
case '}':
n--
case '/':
// Line comment: everything after // is ignored.
if i+1 < len(line) && line[i+1] == '/' {
return n
}
}
}
return n
}

// blockPrompt returns the styled prompt string for a given block depth.
// depth 0 → ">> ", depth 1 → ">> .. ", depth 2 → ">> .... ", etc.
func blockPrompt(depth int) string {
if depth == 0 {
return promptStyle.Render(">> ")
}
return promptStyle.Render(">> " + strings.Repeat("..", depth) + " ")
}
