package cmd

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRootCommand(t *testing.T) {
	cmd := NewRootCmd()

	t.Run("has correct Use", func(t *testing.T) {
		require.Equal(t, "gh-projects", cmd.Use)
	})

	t.Run("has correct Short description", func(t *testing.T) {
		require.Contains(t, cmd.Short, "GitHub Projects")
	})

	t.Run("has correct Long description", func(t *testing.T) {
		require.Contains(t, cmd.Long, "terminal UI")
	})

	t.Run("no args required", func(t *testing.T) {
		err := cmd.Args(cmd, []string{})
		require.NoError(t, err)
	})

	t.Run("unknown args rejected", func(t *testing.T) {
		err := cmd.Args(cmd, []string{"unknown-flag"})
		require.Error(t, err)
	})
}
