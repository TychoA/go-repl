package repl

import (
	"testing"
)

func TestNetBraces(t *testing.T) {
	tests := []struct {
		line string
		want int
	}{
		{`func New() {`, 1},
		{`}`, -1},
		{`if x {`, 1},
		{`} else {`, 0},  // closes one, opens one
		{`fmt.Println("}")`, 0}, // brace inside string literal — ignored
		{`fmt.Println("{")`, 0},
		{`v := "{"`, 0},
		{`// { not a brace`, 0}, // inside line comment
		{`x := 1`, 0},
		{`func f() { return 0 }`, 0}, // net zero — no block mode
		{`switch x {`, 1},
	}

	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			got := netBraces(tt.line)
			if got != tt.want {
				t.Errorf("netBraces(%q) = %d, want %d", tt.line, got, tt.want)
			}
		})
	}
}

func TestBlockAssembly(t *testing.T) {
	// Simulate the Enter-key accumulation logic without a full Bubble Tea program.
	lines := []struct {
		input     string
		wantReady bool // true when the block should be complete after this line
	}{
		{`func New() string {`, false},
		{`v := "bar"`, false},
		{`if true {`, false},
		{`return "inner"`, false},
		{`}`, false},  // closes if, still inside func
		{`return v`, false},
		{`}`, true},   // closes func — block complete
	}

	var accumulated []string
	depth := 0

	for _, tt := range lines {
		accumulated = append(accumulated, tt.input)
		depth += netBraces(tt.input)
		if depth < 0 {
			depth = 0
		}
		ready := depth == 0
		if ready != tt.wantReady {
			t.Errorf("after %q: ready=%v, want %v (depth=%d)", tt.input, ready, tt.wantReady, depth)
		}
	}
}
