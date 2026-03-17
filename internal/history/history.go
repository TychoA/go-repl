// Package history tracks the accumulated Go session state across REPL iterations.
// It stores imports, top-level declarations, package-level variables, and a
// statement history that is replayed via init() to restore mutated state.
package history

import (
"fmt"
"go/ast"
"go/parser"
"go/token"
"strings"
)

// Entry represents a single REPL interaction.
type Entry struct {
Input  string
Output string
IsErr  bool
}

// Session holds the accumulated state for a REPL session.
type Session struct {
imports      map[string]string // import path -> alias
declarations []string          // top-level func/type/const/var blocks

// Variable persistence: := statements are converted to package-level vars.
// stmtHistory replays all statements in init() so mutations also persist.
varDeclKeys []string          // ordered keys (first lhs name) for stable output
varDecls    map[string]string // first-lhs-name → "var r = ring.New(5)"
stmtHistory []string          // all successful statements, := converted to =

entries []Entry
}

// New creates a fresh Session.
func New() *Session {
return &Session{
imports:  make(map[string]string),
varDecls: make(map[string]string),
}
}

// AddEntry records an input/output pair in the display history.
func (s *Session) AddEntry(input, output string, isErr bool) {
s.entries = append(s.entries, Entry{Input: input, Output: output, IsErr: isErr})
}

// Entries returns all recorded interactions.
func (s *Session) Entries() []Entry {
return s.entries
}

// Absorb classifies import/declaration input and merges it into session state.
// Call this for KindImport and KindDeclaration inputs.
func (s *Session) Absorb(input string) {
trimmed := strings.TrimSpace(input)
if trimmed == "" {
return
}

src := "package main\n" + trimmed
fset := token.NewFileSet()
f, err := parser.ParseFile(fset, "", src, parser.ImportsOnly)
if err == nil && len(f.Imports) > 0 {
for _, imp := range f.Imports {
path := strings.Trim(imp.Path.Value, `"`)
alias := ""
if imp.Name != nil {
alias = imp.Name.Name
}
s.imports[path] = alias
}
return
}

src = fmt.Sprintf("package main\n%s", trimmed)
fset = token.NewFileSet()
f2, err := parser.ParseFile(fset, "", src, 0)
if err == nil {
for _, decl := range f2.Decls {
switch decl.(type) {
case *ast.FuncDecl, *ast.GenDecl:
s.declarations = append(s.declarations, trimmed)
return
}
}
}
}

// AbsorbStatement is called after a statement executes successfully.
// It converts any := assignments into package-level var declarations and
// records the statement in stmtHistory for init() replay on future iterations.
func (s *Session) AbsorbStatement(input string) {
trimmed := strings.TrimSpace(input)
if trimmed == "" {
return
}

src := "package main\nfunc _f() {\n" + trimmed + "\n}"
fset := token.NewFileSet()
f, err := parser.ParseFile(fset, "", src, 0)
if err != nil {
s.stmtHistory = append(s.stmtHistory, trimmed)
return
}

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
// Find the first non-blank lhs name to use as the map key.
key := ""
for _, lhs := range assign.Lhs {
ident, ok := lhs.(*ast.Ident)
if ok && ident.Name != "_" {
key = ident.Name
break
}
}
if key == "" {
continue
}
// Convert := to = and prepend var for a package-level declaration.
varDecl := "var " + replaceFirstDefine(trimmed)
if _, exists := s.varDecls[key]; !exists {
s.varDeclKeys = append(s.varDeclKeys, key)
}
s.varDecls[key] = varDecl
}
}

// Store as init-form: := becomes = so all vars are package-level in init().
s.stmtHistory = append(s.stmtHistory, replaceFirstDefine(trimmed))
}

// Imports returns the accumulated import block as Go source.
func (s *Session) Imports() string {
if len(s.imports) == 0 {
return ""
}
var b strings.Builder
b.WriteString("import (\n")
for path, alias := range s.imports {
if alias != "" {
fmt.Fprintf(&b, "\t%s %q\n", alias, path)
} else {
fmt.Fprintf(&b, "\t%q\n", path)
}
}
b.WriteString(")\n")
return b.String()
}

// Declarations returns accumulated top-level declarations as Go source.
func (s *Session) Declarations() string {
return strings.Join(s.declarations, "\n") + "\n"
}

// VarDeclarations returns package-level variable declarations for all variables
// introduced by := statements in previous iterations.
func (s *Session) VarDeclarations() string {
if len(s.varDeclKeys) == 0 {
return ""
}
var b strings.Builder
for _, key := range s.varDeclKeys {
b.WriteString(s.varDecls[key])
b.WriteString("\n")
}
return b.String()
}

// InitBody returns the statement history for use in an init() function.
// Re-running all prior statements restores both variable values and mutations.
func (s *Session) InitBody() string {
return strings.Join(s.stmtHistory, "\n")
}

// InputKind classifies a line of user input.
type InputKind int

const (
KindStatement   InputKind = iota // expression or statement — runs inside main()
KindImport                       // import declaration — absorbed directly
KindDeclaration                  // top-level var/func/type/const — absorbed directly
)

// Classify determines what kind of Go construct the input is.
func Classify(input string) InputKind {
trimmed := strings.TrimSpace(input)

src := "package main\n" + trimmed
fset := token.NewFileSet()
f, err := parser.ParseFile(fset, "", src, parser.ImportsOnly)
if err == nil && len(f.Imports) > 0 {
return KindImport
}

src = "package main\n" + trimmed
fset = token.NewFileSet()
f2, err := parser.ParseFile(fset, "", src, 0)
if err == nil {
for _, decl := range f2.Decls {
switch decl.(type) {
case *ast.FuncDecl, *ast.GenDecl:
return KindDeclaration
}
}
}

return KindStatement
}

// Reset clears all accumulated state and display history.
func (s *Session) Reset() {
s.imports = make(map[string]string)
s.declarations = nil
s.varDeclKeys = nil
s.varDecls = make(map[string]string)
s.stmtHistory = nil
s.entries = nil
}

// replaceFirstDefine replaces the first := with = in a statement string.
// Used to convert short variable declarations to assignments for init() replay.
func replaceFirstDefine(stmt string) string {
return strings.Replace(stmt, ":=", "=", 1)
}
