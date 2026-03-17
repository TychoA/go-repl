package cmd

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
	"github.com/tatsma/go-repl/internal/repl"
)

var rootCmd = &cobra.Command{
	Use:   "go-repl",
	Short: "An interactive Go REPL for the terminal",
	Long: `go-repl lets you write and run Go code interactively in your terminal,
similar to Python's REPL. Type Go expressions and see the results immediately.

Built-in commands:
  :reset   clear the session state
  :help    show available commands
  :quit    exit (also Ctrl+C)`,
	RunE: func(cmd *cobra.Command, args []string) error {
		p := tea.NewProgram(repl.New(), tea.WithAltScreen())
		if _, err := p.Run(); err != nil {
			return fmt.Errorf("repl error: %w", err)
		}
		return nil
	},
}

// Execute is the entry point called from main.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
