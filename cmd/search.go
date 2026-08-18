package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/bala/notes/internal/core"
	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:   "search [query]",
	Short: "search notes by title or tag",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := getStore()
		if err != nil {
			return err
		}
		defer store.Close()

		tag, _ := cmd.Flags().GetString("tag")

		var notes []core.Note
		if tag != "" {
			notes, err = store.SearchByTag(tag)
		} else if len(args) > 0 {
			notes, err = store.SearchNotes(args[0])
		} else {
			notes, err = store.ListNotes("")
		}

		if err != nil {
			return err
		}

		if len(notes) == 0 {
			fmt.Println("no matches")
			return nil
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintf(w, "TITLE\tSLUG\tTAGS\n")
		for _, n := range notes {
			fmt.Fprintf(w, "%s\t%s\t%s\n", n.Title, n.Slug, n.Tags)
		}
		w.Flush()
		return nil
	},
}

func init() {
	searchCmd.Flags().StringP("tag", "t", "", "filter by tag")
	rootCmd.AddCommand(searchCmd)
}
