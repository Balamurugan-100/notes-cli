package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var wsCmd = &cobra.Command{
	Use:     "ws",
	Aliases: []string{"workspace"},
	Short:   "manage workspaces",
}

var wsCreateCmd = &cobra.Command{
	Use:   "create [name]",
	Short: "create a new workspace",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := getStore()
		if err != nil {
			return err
		}
		defer store.Close()

		if err := store.CreateWorkspace(args[0]); err != nil {
			return err
		}
		fmt.Printf("workspace created: %s\n", args[0])
		return nil
	},
}

var wsUseCmd = &cobra.Command{
	Use:   "use [name]",
	Short: "switch to a workspace",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := getStore()
		if err != nil {
			return err
		}
		defer store.Close()

		if err := store.UseWorkspace(args[0]); err != nil {
			return err
		}
		fmt.Printf("switched to workspace: %s\n", args[0])
		return nil
	},
}

var wsListCmd = &cobra.Command{
	Use:   "list",
	Short: "list all workspaces",
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := getStore()
		if err != nil {
			return err
		}
		defer store.Close()

		workspaces, err := store.ListWorkspaces()
		if err != nil {
			return err
		}

		current := store.CurrentWorkspace()
		for _, ws := range workspaces {
			marker := "  "
			if ws == current {
				marker = "* "
			}
			fmt.Printf("%s%s\n", marker, ws)
		}
		return nil
	},
}

var wsRmCmd = &cobra.Command{
	Use:   "rm [name]",
	Short: "delete a workspace",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := getStore()
		if err != nil {
			return err
		}
		defer store.Close()

		if err := store.DeleteWorkspace(args[0]); err != nil {
			return err
		}
		fmt.Printf("workspace deleted: %s\n", args[0])
		return nil
	},
}

func init() {
	wsCmd.AddCommand(wsCreateCmd, wsUseCmd, wsListCmd, wsRmCmd)
	rootCmd.AddCommand(wsCmd)
}
