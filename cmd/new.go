package cmd

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
	"github.com/bala/notes/internal/config"
	"github.com/bala/notes/internal/core"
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

		var title, ws, templateName string

		if len(args) == 0 {
			title, ws, templateName, err = tui.RunNewNote(store)
			if err != nil {
				return err
			}
			if title == "" {
				return nil
			}
		} else {
			title = args[0]
			ws, _ = cmd.Flags().GetString("workspace")
			templateName, _ = cmd.Flags().GetString("template")
		}

		tags, _ := cmd.Flags().GetString("tags")

		if ws == "" {
			ws = store.CurrentWorkspace()
		}

		var templateContent string
		if templateName != "" {
			templateContent, err = core.GetTemplate(getRoot(), templateName)
			if err != nil {
				return err
			}
		}

		note, existed, err := store.CreateNoteWithTemplate(title, ws, tags, templateContent, templateName)
		if err != nil {
			return err
		}
		filePath := store.AbsPath(note.FilePath)

		if existed {
			fmt.Printf("opened: %s (%s)\n", note.Title, note.FilePath)
		} else {
			fmt.Printf("created: %s (%s)\n", note.Title, note.FilePath)
		}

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
	newCmd.Flags().StringP("template", "T", "", "template to use")
	newCmd.Flags().BoolP("no-edit", "n", false, "create without opening editor")
	rootCmd.AddCommand(newCmd)
}