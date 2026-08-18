package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "list notes in current workspace",
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := getStore()
		if err != nil {
			return err
		}
		defer store.Close()

		all, _ := cmd.Flags().GetBool("all")
		workspace := ""
		if all {
			workspace = "*"
		}

		notes, err := store.ListNotes(workspace)
		if err != nil {
			return err
		}

		if len(notes) == 0 {
			fmt.Println("no notes")
			return nil
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintf(w, "TITLE\tSLUG\tTAGS\tUPDATED\n")
		for _, n := range notes {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", n.Title, n.Slug, n.Tags, n.UpdatedAt.Format("Jan 02 15:04"))
		}
		w.Flush()
		return nil
	},
}

func init() {
	listCmd.Flags().BoolP("all", "a", false, "list across all workspaces")
	rootCmd.AddCommand(listCmd)
}
