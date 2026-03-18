// Package executor builds a complete Go source file from the current session
// state plus new user input, runs it via `go run`, and returns the output.
package executor

import (
"bytes"
"fmt"
"go/ast"
"go/parser"
"go/token"
"os"
"os/exec"
"path/filepath"
"strings"

"golang.org/x/tools/imports"

"github.com/TychoA/go-repl/internal/history"
)

// Result holds the output of a single execution.
type Result struct {
Output string
IsErr  bool
}

// Run compiles and runs the given input in the context of the session state.
// Compiler errors are returned as Result{IsErr: true}, not as Go errors.
func Run(session *history.Session, input string) (Result, error) {
src := buildSource(session, input)

dir, err := os.MkdirTemp("", "go-repl-*")
if err != nil {
return Result{}, fmt.Errorf("create temp dir: %w", err)
}
defer os.RemoveAll(dir)

file := filepath.Join(dir, "main.go")

// Run goimports to remove accumulated imports that aren't used in this
// iteration and add any missing ones.
if processed, err := imports.Process(file, []byte(src), nil); err == nil {
src = string(processed)
}

if err := os.WriteFile(file, []byte(src), 0600); err != nil {
return Result{}, fmt.Errorf("write temp file: %w", err)
}

var stdout, stderr bytes.Buffer
cmd := exec.Command("go", "run", file)
cmd.Stdout = &stdout
cmd.Stderr = &stderr

runErr := cmd.Run()
if runErr != nil {
errMsg := cleanGoRunError(stderr.String(), file)
return Result{Output: errMsg, IsErr: true}, nil
}

return Result{Output: stdout.String()}, nil
}

// buildSource assembles a complete Go source file from session state + new input.
func buildSource(session *history.Session, input string) string {
var b strings.Builder

b.WriteString("package main\n\n")

// Accumulated imports — goimports will prune any that go unused.
if imp := session.Imports(); imp != "" {
b.WriteString(imp)
b.WriteString("\n")
}

// Package-level variable declarations converted from prior := statements.
// These give each variable its type and initial value across iterations.
if varDecls := session.VarDeclarations(); varDecls != "" {
b.WriteString(varDecls)
b.WriteString("\n")
}

// Top-level declarations (func/type/const/var blocks) from prior iterations.
if decl := session.Declarations(); strings.TrimSpace(decl) != "" {
b.WriteString(decl)
b.WriteString("\n")
}

// init() replays all prior statements in order, restoring mutated state.
// stdout/stderr are redirected to /dev/null so replay output is suppressed —
// only main()'s output is shown to the user.
if initBody := session.InitBody(); initBody != "" {
b.WriteString("func init() {\n")
b.WriteString("\t_null, _ := os.Open(os.DevNull)\n")
b.WriteString("\t_stdout, _stderr := os.Stdout, os.Stderr\n")
b.WriteString("\tos.Stdout, os.Stderr = _null, _null\n")
b.WriteString("\tdefer func() { os.Stdout, os.Stderr = _stdout, _stderr; _null.Close() }()\n")
b.WriteString(indent(initBody))
b.WriteString("\n}\n\n")
}

body := suppressUnusedVars(strings.TrimSpace(input))

b.WriteString("func main() {\n")
b.WriteString(indent(body))
b.WriteString("\n}\n")

return b.String()
}

// suppressUnusedVars appends `_ = varname` for every variable introduced by :=
// in the user's input, preventing "declared and not used" compiler errors when
// a variable is declared but not yet used in the same statement.
func suppressUnusedVars(input string) string {
src := "package main\nfunc _f() {\n" + input + "\n}"
fset := token.NewFileSet()
f, err := parser.ParseFile(fset, "", src, 0)
if err != nil {
return input
}

var vars []string
for _, decl := range f.Decls {
fn, ok := decl.(*ast.FuncDecl)
if !ok || fn.Body == nil {
continue
}
for _, stmt := range fn.Body.List {
assign, ok := stmt.(*ast.AssignStmt)
if !ok || assign.Tok != token.DEFINE {
continue
}
for _, lhs := range assign.Lhs {
ident, ok := lhs.(*ast.Ident)
if ok && ident.Name != "_" {
vars = append(vars, ident.Name)
}
}
}
}

if len(vars) == 0 {
return input
}

var b strings.Builder
b.WriteString(input)
for _, v := range vars {
b.WriteString("\n_ = " + v)
}
return b.String()
}

func indent(s string) string {
lines := strings.Split(s, "\n")
for i, l := range lines {
if l != "" {
lines[i] = "\t" + l
}
}
return strings.Join(lines, "\n")
}

// cleanGoRunError strips the temp file path from compiler output for cleaner display.
func cleanGoRunError(stderr, file string) string {
cleaned := strings.ReplaceAll(stderr, file+":", "")
cleaned = strings.ReplaceAll(cleaned, file, "")
lines := strings.Split(strings.TrimSpace(cleaned), "\n")
var out []string
for _, l := range lines {
if !strings.HasPrefix(l, "exit status") {
out = append(out, l)
}
}
return strings.TrimSpace(strings.Join(out, "\n"))
}
