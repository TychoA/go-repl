package history

import (
	"testing"
)

func TestAbsorbStatementCreatesVarDecl(t *testing.T) {
	s := New()
	s.AbsorbStatement(`r := ring.New(5)`)
	if s.VarDeclarations() == "" {
		t.Fatal("expected var declaration after absorbing := statement")
	}
	if !containsStr(s.VarDeclarations(), "var r =") {
		t.Errorf("expected 'var r =' in var decls, got: %s", s.VarDeclarations())
	}
}

func TestAbsorbStatementMutationInInitBody(t *testing.T) {
	s := New()
	s.AbsorbStatement(`r := ring.New(5)`)
	s.AbsorbStatement(`r.Value = 1`)
	body := s.InitBody()
	if !containsStr(body, "r.Value = 1") {
		t.Errorf("expected mutation in init body, got: %s", body)
	}
}

func TestAbsorbStatementDefineConvertedToAssign(t *testing.T) {
	s := New()
	s.AbsorbStatement(`x := 42`)
	body := s.InitBody()
	if containsStr(body, ":=") {
		t.Errorf("init body should not contain :=, got: %s", body)
	}
	if !containsStr(body, "x = 42") {
		t.Errorf("expected 'x = 42' in init body, got: %s", body)
	}
}

func TestResetClearsVarState(t *testing.T) {
	s := New()
	s.AbsorbStatement(`x := 1`)
	s.Reset()
	if s.VarDeclarations() != "" || s.InitBody() != "" {
		t.Error("Reset should clear var declarations and statement history")
	}
}

func TestAbsorbImport(t *testing.T) {
	s := New()
	s.Absorb(`import "fmt"`)
	got := s.Imports()
	if got == "" {
		t.Fatal("expected import block, got empty string")
	}
	if !contains(got, "fmt") {
		t.Errorf("expected fmt in imports, got: %s", got)
	}
}

func TestAbsorbDeclaration(t *testing.T) {
	s := New()
	s.Absorb("var x = 42")
	if len(s.declarations) == 0 {
		t.Fatal("expected declaration to be absorbed")
	}
}

func TestAbsorbStatementNotPersisted(t *testing.T) {
	s := New()
	s.Absorb(`fmt.Println("hello")`)
	if len(s.declarations) != 0 {
		t.Errorf("statements should not be persisted as declarations")
	}
	if len(s.imports) != 0 {
		t.Errorf("statements should not be persisted as imports")
	}
}

func TestReset(t *testing.T) {
	s := New()
	s.Absorb(`import "fmt"`)
	s.Absorb("var x = 1")
	s.AddEntry("input", "output", false)
	s.Reset()
	if len(s.imports) != 0 || len(s.declarations) != 0 || len(s.entries) != 0 {
		t.Error("Reset should clear all state")
	}
}

func TestImportAlias(t *testing.T) {
	s := New()
	s.Absorb(`import f "fmt"`)
	got := s.Imports()
	if !contains(got, "f") {
		t.Errorf("expected alias in imports, got: %s", got)
	}
}

func TestClassify(t *testing.T) {
	tests := []struct {
		input string
		want  InputKind
	}{
		{`import "fmt"`, KindImport},
		{"import (\n\t\"fmt\"\n\t\"os\"\n)", KindImport},
		{"var x = 42", KindDeclaration},
		{"func greet() string { return \"hi\" }", KindDeclaration},
		{"type Foo struct{}", KindDeclaration},
		{"const Pi = 3.14", KindDeclaration},
		{`fmt.Println("hello")`, KindStatement},
		{"x := 10", KindStatement},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := Classify(tt.input)
			if got != tt.want {
				t.Errorf("Classify(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsStr(s, substr))
}

func containsStr(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
