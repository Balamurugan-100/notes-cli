package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/bala/notes/internal/tui"
)

var rmCmd = &cobra.Command{
	Use:     "rm [slug]",
	Aliases: []string{"delete", "del"},
	Short:   "delete a note (interactive picker if no slug)",
	Args:    cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := getStore()
		if err != nil {
			return err
		}
		defer store.Close()

		var slug string

		if len(args) == 0 {
			slug, err = tui.RunDelete(store)
			if err != nil {
				return err
			}
			if slug == "" {
				return nil
			}
		} else {
			slug = args[0]
		}

		force, _ := cmd.Flags().GetBool("force")
		if !force {
			note, err := store.GetNote(slug)
			if err != nil {
				return err
			}
			fmt.Printf("delete '%s'? (y/N): ", note.Title)
			var answer string
			fmt.Scanln(&answer)
			if answer != "y" && answer != "Y" {
				fmt.Println("cancelled")
				return nil
			}
		}

		if err := store.DeleteNote(slug); err != nil {
			return err
		}
		fmt.Printf("deleted: %s\n", slug)
		return nil
	},
}

func init() {
	rmCmd.Flags().BoolP("force", "f", false, "skip confirmation")
	rootCmd.AddCommand(rmCmd)
}
