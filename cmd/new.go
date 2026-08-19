package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/bala/notes/internal/config"
	"github.com/bala/notes/internal/core"
	"github.com/bala/notes/internal/template"
	"github.com/bala/notes/internal/tui"
)

var newCmd = &cobra.Command{
	Use:   "new [title]",
	Short: "create a new note (interactive if no title given)",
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

		var title, ws, tmpl string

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
			tmpl, _ = cmd.Flags().GetString("template")
		}

		tags, _ := cmd.Flags().GetString("tags")

		if ws == "" {
			ws = store.CurrentWorkspace()
		}

		var filePath string

		if tmpl != "" {
			slug := core.Slugify(title)
			data := template.TemplateData{
				Title:     title,
				Slug:      slug,
				Date:      template.Now(),
				Workspace: ws,
				Tags:      tags,
			}

			relPath := filepath.Join(ws, slug+".md")
			filePath = filepath.Join(getRoot(), ".notes", relPath)

			if err := template.RenderToFile(tmpl, data, filePath); err != nil {
				return err
			}

			fmt.Printf("created: %s (%s) [template: %s]\n", title, relPath, tmpl)
		} else {
			note, err := store.CreateNote(title, ws, tags)
			if err != nil {
				return err
			}
			filePath = store.AbsPath(note.FilePath)
			fmt.Printf("created: %s (%s)\n", note.Title, note.FilePath)
		}

		noEdit, _ := cmd.Flags().GetBool("no-edit")
		if noEdit {
			return nil
		}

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
	newCmd.Flags().StringP("template", "T", "", "template (learning, task, meeting, quick, project, bug)")
	newCmd.Flags().BoolP("no-edit", "n", false, "create without opening editor")
	rootCmd.AddCommand(newCmd)
}