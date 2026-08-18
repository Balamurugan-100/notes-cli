package cmd

import (
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/bala/notes/internal/core"
)

var rootCmd = &cobra.Command{
	Use:   "notes",
	Short: "fast, terminal-first notes with workspaces",
	Long:  "a CLI notes app backed by markdown files and sqlite. use nvim to edit.",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func getRoot() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".notes-app")
}

func getStore() (*core.Store, error) {
	return core.NewStore(getRoot())
}
