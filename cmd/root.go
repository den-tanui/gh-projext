package cmd

import (
	"github.com/spf13/cobra"
)

// NewRootCmd creates the root cobra command for gh-projects
func NewRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "gh-projects",
		Short: "A GitHub CLI extension for viewing GitHub Projects as a TUI",
		Long: `gh-projects renders GitHub Projects (v2) as an interactive terminal UI
with kanban board and spreadsheet table views.

Usage:
  gh projects              Launch interactive project picker
  gh projects <owner>/<number>  Open a specific project`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			// TODO: Initialize TUI (Task 13)
			return nil
		},
	}

	return cmd
}
