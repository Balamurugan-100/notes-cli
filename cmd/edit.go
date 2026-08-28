package cmd

import (
	"os"
	"os/exec"

	"github.com/spf13/cobra"
	"github.com/bala/notes/internal/config"
	"github.com/bala/notes/internal/crypto"
	"github.com/bala/notes/internal/tui"
)

var editCmd = &cobra.Command{
	Use:   "edit [slug]",
	Short: "open note in editor (interactive picker if no slug)",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := getStore()
		if err != nil {
			return err
		}
		defer store.Close()

		db := store.DB()
		cfg := config.New(db)
		editor := cfg.Editor()

		var filePath string

		if len(args) == 0 {
			filePath, err = tui.RunPicker(store)
			if err != nil {
				return err
			}
			if filePath == "" {
				return nil
			}
		} else {
			note, err := store.GetNote(args[0])
			if err != nil {
				return err
			}
			filePath = store.NoteFilePath(note.Slug)
		}

		if crypto.HasPassword(getRoot()) && crypto.IsEncrypted(filePath) {
			if pw, err := crypto.LoadPassword(getRoot()); err == nil {
				_ = crypto.DecryptFile(filePath, pw)
			}
		}

		c := exec.Command(editor, filePath)
		c.Stdin = os.Stdin
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		return c.Run()
	},
}

func init() {
	rootCmd.AddCommand(editCmd)
}