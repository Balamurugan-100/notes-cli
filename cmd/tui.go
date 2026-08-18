package cmd

import (
	"github.com/spf13/cobra"
	"github.com/bala/notes/internal/config"
	"github.com/bala/notes/internal/tui"
)

var tuiCmd = &cobra.Command{
	Use:   "tui",
	Short: "interactive terminal UI",
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := getStore()
		if err != nil {
			return err
		}
		defer store.Close()

		db := store.DB()
		cfg := config.New(db)
		editor := cfg.Editor()

		return tui.Run(store, editor)
	},
}

func init() {
	rootCmd.AddCommand(tuiCmd)
}
