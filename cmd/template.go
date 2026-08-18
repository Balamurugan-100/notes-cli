package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"github.com/bala/notes/internal/template"
)

var templateCmd = &cobra.Command{
	Use:     "template",
	Aliases: []string{"tmpl"},
	Short:   "manage note templates",
}

var templateListCmd = &cobra.Command{
	Use:   "list",
	Short: "list available templates",
	Run: func(cmd *cobra.Command, args []string) {
		names := template.List()
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintf(w, "TEMPLATE\tDESCRIPTION\n")
		for _, name := range names {
			desc := map[string]string{
				"learning": "personal learnings & insights",
				"task":     "work task with learnings",
				"meeting":  "meeting notes",
				"quick":    "minimal note",
				"project":  "project overview & progress",
				"bug":      "bug report & fix",
			}
			d := desc[name]
			if d == "" {
				d = name
			}
			fmt.Fprintf(w, "%s\t%s\n", name, d)
		}
		w.Flush()
	},
}

var templateShowCmd = &cobra.Command{
	Use:   "show [name]",
	Short: "preview a template",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		content, err := template.Get(args[0])
		if err != nil {
			return err
		}
		fmt.Print(content)
		return nil
	},
}

func init() {
	templateCmd.AddCommand(templateListCmd, templateShowCmd)
	rootCmd.AddCommand(templateCmd)
}
