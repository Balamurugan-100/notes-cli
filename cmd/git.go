package cmd

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/bala/notes/internal/crypto"
	"github.com/bala/notes/internal/git"
	"github.com/spf13/cobra"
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
		root := getRoot()
		g := git.New(root)

		out, err := g.Status()
		if err != nil {
			return err
		}
		dirty := len(strings.TrimSpace(out)) > 0 && !strings.Contains(out, "nothing to commit")
		if dirty {
			fmt.Println("local changes detected, stashing...")
			if err := g.Stash(); err != nil {
				return fmt.Errorf("stash: %w", err)
			}
		}

		if err := g.Pull(); err != nil {
			return err
		}

		if dirty {
			fmt.Println("restoring stashed changes...")
			if err := g.StashPop(); err != nil {
				fmt.Printf("warning: stash pop failed, run 'git stash pop' manually: %v\n", err)
			}
		}

		if crypto.HasPassword(root) {
			password, err := crypto.LoadPassword(root)
			if err != nil {
				return err
			}
			notesDir := filepath.Join(root, ".notes")
			fmt.Println("decrypting...")
			if err := crypto.DecryptDir(notesDir, password); err != nil {
				return fmt.Errorf("decrypt: %w", err)
			}
		}
		return nil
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
		root := getRoot()
		g := git.New(root)
		if crypto.HasPassword(root) {
			password, err := crypto.LoadPassword(root)
			if err != nil {
				return err
			}
			notesDir := filepath.Join(root, ".notes")
			fmt.Println("encrypting...")
			if err := crypto.EncryptDir(notesDir, password); err != nil {
				return fmt.Errorf("encrypt: %w", err)
			}
		}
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
