package cmd

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
	"github.com/bala/notes/internal/config"
	"github.com/bala/notes/internal/tui"
)

var newCmd = &cobra.Command{
	Use:   "new [title]",
	Short: "create a new note",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := getStore()
		if err != nil {
			return err
		}
		defer store.Close()

		var title, ws string

		if len(args) == 0 {
			title, ws, err = tui.RunNewNote(store)
			if err != nil {
				return err
			}
			if title == "" {
				return nil
			}
		} else {
			title = args[0]
			ws, _ = cmd.Flags().GetString("workspace")
		}

		tags, _ := cmd.Flags().GetString("tags")

		if ws == "" {
			ws = store.CurrentWorkspace()
		}

		note, err := store.CreateNote(title, ws, tags)
		if err != nil {
			return err
		}
		filePath := store.AbsPath(note.FilePath)
		fmt.Printf("created: %s (%s)\n", note.Title, note.FilePath)

		noEdit, _ := cmd.Flags().GetBool("no-edit")
		if noEdit {
			return nil
		}

		db := store.DB()
		cfg := config.New(db)
		editor := cfg.Editor()

		c := exec.Command(editor, filePath)
		c.Stdin = os.Stdin
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		return c.Run()
	},
}

func init() {
	newCmd.Flags().StringP("tags", "t", "", "comma-separated tags")
	newCmd.Flags().StringP("workspace", "w", "", "workspace (default: current)")
	newCmd.Flags().BoolP("no-edit", "n", false, "create without opening editor")
	rootCmd.AddCommand(newCmd)
}