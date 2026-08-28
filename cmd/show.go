package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/bala/notes/internal/crypto"
	"github.com/spf13/cobra"
)

var showCmd = &cobra.Command{
	Use:   "show [slug]",
	Short: "show note content",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := getStore()
		if err != nil {
			return err
		}
		defer store.Close()

		note, err := store.GetNote(args[0])
		if err != nil {
			return err
		}

		filePath := store.NoteFilePath(note.Slug)
		data, err := os.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("reading file: %w", err)
		}

		// transparent decrypt for local plaintext usage (sync leaves encrypted
		// in Git but decrypts after push; show should still work if file is
		// encrypted e.g. after a failed sync or fresh clone before pull)
		if crypto.HasPassword(getRoot()) && crypto.IsEncrypted(filePath) {
			// decrypt in-memory without mutating file on disk
			if pw, err := crypto.LoadPassword(getRoot()); err == nil {
				// write to temp, decrypt, read back to avoid duplicating logic
				tmp := filepath.Join(os.TempDir(), "notes-show-"+note.Slug)
				_ = os.WriteFile(tmp, data, 0600)
				_ = crypto.DecryptFile(tmp, pw)
				if dec, err := os.ReadFile(tmp); err == nil {
					data = dec
				}
				_ = os.Remove(tmp)
			}
		}

		fmt.Print(string(data))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(showCmd)
}
