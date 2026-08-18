package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/bala/notes/internal/git"
)

var gitCmd = &cobra.Command{
	Use:   "git",
	Short: "git operations for notes",
}

var gitInitCmd = &cobra.Command{
	Use:   "init",
	Short: "initialize git repo for notes",
	RunE: func(cmd *cobra.Command, args []string) error {
		g := git.New(getRoot())
		if err := g.Init(); err != nil {
			return err
		}
		fmt.Println("git repo initialized in ~/.notes-app/.notes/")
		return nil
	},
}

var gitRemoteCmd = &cobra.Command{
	Use:   "remote",
	Short: "manage git remotes",
}

var gitRemoteAddCmd = &cobra.Command{
	Use:   "add [name] [url]",
	Short: "add git remote",
	Args:  cobra.RangeArgs(1, 2),
	RunE: func(cmd *cobra.Command, args []string) error {
		g := git.New(getRoot())
		name := "origin"
		url := args[0]
		if len(args) == 2 {
			name = args[0]
			url = args[1]
		}
		if err := g.AddRemote(name, url); err != nil {
			return err
		}
		fmt.Printf("remote %s added: %s\n", name, url)
		return nil
	},
}

var gitStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "show git status",
	RunE: func(cmd *cobra.Command, args []string) error {
		g := git.New(getRoot())
		out, err := g.Status()
		if err != nil {
			return err
		}
		fmt.Println(out)
		return nil
	},
}

var gitPullCmd = &cobra.Command{
	Use:   "pull",
	Short: "pull notes from remote",
	RunE: func(cmd *cobra.Command, args []string) error {
		g := git.New(getRoot())
		return g.Pull()
	},
}

var gitPushCmd = &cobra.Command{
	Use:   "push",
	Short: "push notes to remote",
	RunE: func(cmd *cobra.Command, args []string) error {
		g := git.New(getRoot())
		return g.Push()
	},
}

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "add all, commit, and push",
	RunE: func(cmd *cobra.Command, args []string) error {
		g := git.New(getRoot())
		if err := g.Sync(); err != nil {
			return err
		}
		fmt.Println("synced")
		return nil
	},
}

func init() {
	gitRemoteCmd.AddCommand(gitRemoteAddCmd)
	gitCmd.AddCommand(gitInitCmd, gitRemoteCmd, gitStatusCmd, gitPullCmd, gitPushCmd)
	rootCmd.AddCommand(gitCmd, syncCmd)
}
