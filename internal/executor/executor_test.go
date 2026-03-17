package executor

import (
	"strings"
	"testing"

	"github.com/tatsma/go-repl/internal/history"
)

func TestRunPrintln(t *testing.T) {
	tests := []struct {
		name    string
		imports []string
		input   string
		want    string
		isErr   bool
	}{
		{
			name:    "fmt.Println",
			imports: []string{`import "fmt"`},
			input:   `fmt.Println("hello")`,
			want:    "hello\n",
		},
		{
			name:  "arithmetic expression via fmt",
			imports: []string{`import "fmt"`},
			input: `fmt.Println(1 + 2)`,
			want:  "3\n",
		},
		{
			name:  "compile error surfaces as output",
			input: `this is not valid go`,
			isErr: true,
		},
		{
			name:    "multiple statements",
			imports: []string{`import "fmt"`},
			input:   "x := 10\nfmt.Println(x)",
			want:    "10\n",
		},
		{
			name:    "string formatting",
			imports: []string{`import "fmt"`},
			input:   `fmt.Printf("hi %s\n", "world")`,
			want:    "hi world\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := history.New()
			for _, imp := range tt.imports {
				s.Absorb(imp)
			}

			result, err := Run(s, tt.input)
			if err != nil {
				t.Fatalf("unexpected tool error: %v", err)
			}
			if result.IsErr != tt.isErr {
				t.Errorf("IsErr=%v, want %v; output: %s", result.IsErr, tt.isErr, result.Output)
			}
			if !tt.isErr && result.Output != tt.want {
				t.Errorf("output=%q, want %q", result.Output, tt.want)
			}
		})
	}
}

func TestBuildSource(t *testing.T) {
	s := history.New()
	s.Absorb(`import "fmt"`)

	src := buildSource(s, `fmt.Println("test")`)

	if !strings.Contains(src, "package main") {
		t.Error("missing package declaration")
	}
	if !strings.Contains(src, `"fmt"`) {
		t.Error("missing fmt import")
	}
	if !strings.Contains(src, "func main()") {
		t.Error("missing main function")
	}
	if !strings.Contains(src, `fmt.Println("test")`) {
		t.Error("missing user input in main")
	}
}

func TestInitOutputSuppressed(t *testing.T) {
	// fmt.Println in a prior iteration must not appear in subsequent output.
	s := history.New()
	s.Absorb(`import "fmt"`)

	r1, err := Run(s, `fmt.Println("hello")`)
	if err != nil || r1.IsErr {
		t.Fatalf("first run failed: err=%v output=%s", err, r1.Output)
	}
	s.AbsorbStatement(`fmt.Println("hello")`)

	// Second iteration: stmtHistory now contains fmt.Println("hello").
	// Its output must be suppressed; only the new statement's output is shown.
	r2, err := Run(s, `fmt.Println("world")`)
	if err != nil {
		t.Fatalf("unexpected tool error: %v", err)
	}
	if r2.IsErr {
		t.Fatalf("unexpected error: %s", r2.Output)
	}
	if r2.Output != "world\n" {
		t.Errorf("output=%q, want %q (init output must be suppressed)", r2.Output, "world\n")
	}
}

func TestVariablePersistsAcrossIterations(t *testing.T) {
	// Reproduces the reported bug: r defined in one iteration, used in the next.
	s := history.New()
	s.Absorb(`import "container/ring"`)

	r1, err := Run(s, `r := ring.New(5)`)
	if err != nil || r1.IsErr {
		t.Fatalf("first run failed: err=%v output=%s", err, r1.Output)
	}
	s.AbsorbStatement(`r := ring.New(5)`)

	// r.Value = 1 must not fail with "undefined: r"
	r2, err := Run(s, `r.Value = 1`)
	if err != nil {
		t.Fatalf("unexpected tool error: %v", err)
	}
	if r2.IsErr {
		t.Errorf("expected no error, got: %s", r2.Output)
	}
}

func TestMutationPersists(t *testing.T) {
	// Mutation (r.Value = 1) should be visible in subsequent iterations.
	s := history.New()
	s.Absorb(`import "fmt"`)
	s.Absorb(`import "container/ring"`)

	_, err := Run(s, `r := ring.New(5)`)
	if err != nil {
		t.Fatal(err)
	}
	s.AbsorbStatement(`r := ring.New(5)`)

	_, err = Run(s, `r.Value = 1`)
	if err != nil {
		t.Fatal(err)
	}
	s.AbsorbStatement(`r.Value = 1`)

	result, err := Run(s, `fmt.Println(r.Value)`)
	if err != nil {
		t.Fatalf("unexpected tool error: %v", err)
	}
	if result.IsErr {
		t.Fatalf("unexpected execution error: %s", result.Output)
	}
	if result.Output != "1\n" {
		t.Errorf("output=%q, want %q", result.Output, "1\n")
	}
}

func TestUnusedImportAcrossIterations(t *testing.T) {
	// Reproduces the reported bug: fmt is imported and used once, then a new
	// import is added and a variable declared — fmt should not cause an error.
	s := history.New()
	s.Absorb(`import "fmt"`)

	// First iteration: use fmt.
	r1, err := Run(s, `fmt.Println("foo")`)
	if err != nil || r1.IsErr {
		t.Fatalf("first run failed: err=%v output=%s", err, r1.Output)
	}

	// Second iteration: add container/ring.
	s.Absorb(`import "container/ring"`)

	// Third iteration: declare q — fmt is now "unused" in this iteration.
	r2, err := Run(s, `q := ring.New(5)`)
	if err != nil {
		t.Fatalf("unexpected tool error: %v", err)
	}
	if r2.IsErr {
		t.Errorf("expected no error, got: %s", r2.Output)
	}
}

func TestSuppressUnusedVars(t *testing.T) {
	tests := []struct {
		name  string
		input string
		hasVar bool
	}{
		{"no vars", `fmt.Println("x")`, false},
		{"single var", `x := 42`, true},
		{"multi var", `x, y := 1, 2`, true},
		{"blank ident ignored", `_ = 5`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := suppressUnusedVars(tt.input)
			hasSuppressor := strings.Contains(result, "_ =")
			if tt.hasVar && !hasSuppressor {
				t.Errorf("expected suppressor in output, got: %s", result)
			}
			if !tt.hasVar && hasSuppressor && !strings.Contains(tt.input, "_ =") {
				t.Errorf("unexpected suppressor in output: %s", result)
			}
		})
	}
}

func TestRunWithDeclaration(t *testing.T) {
	s := history.New()
	s.Absorb(`import "fmt"`)
	s.Absorb(`func greet(name string) string { return "Hello, " + name }`)

	result, err := Run(s, `fmt.Println(greet("Go"))`)
	if err != nil {
		t.Fatalf("unexpected tool error: %v", err)
	}
	if result.IsErr {
		t.Fatalf("unexpected execution error: %s", result.Output)
	}
	if result.Output != "Hello, Go\n" {
		t.Errorf("output=%q, want %q", result.Output, "Hello, Go\n")
	}
}
