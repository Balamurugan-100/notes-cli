package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/bala/notes/internal/crypto"
	"github.com/bala/notes/internal/git"
	"github.com/spf13/cobra"
)

var setupCmd = &cobra.Command{
	Use:   "setup",
	Short: "set up notes with github repo and encryption password",
	RunE: func(cmd *cobra.Command, args []string) error {
		reader := bufio.NewReader(os.Stdin)
		root := getRoot()

		fmt.Print("GitHub repo URL: ")
		repoURL, _ := reader.ReadString('\n')
		repoURL = strings.TrimSpace(repoURL)
		if repoURL == "" {
			return fmt.Errorf("repo URL required")
		}

		fmt.Print("Encryption password: ")
		password, _ := reader.ReadString('\n')
		password = strings.TrimSpace(password)
		if password == "" {
			return fmt.Errorf("password required")
		}

		if err := crypto.SavePassword(root, password); err != nil {
			return fmt.Errorf("saving password: %w", err)
		}
		fmt.Println("password saved locally")

		g := git.New(root)
		if !g.IsRepo() {
			if err := g.Init(); err != nil {
				return fmt.Errorf("git init: %w", err)
			}
		}
		if err := g.AddRemote("origin", repoURL); err != nil {
			_ = g.SetRemoteURL("origin", repoURL)
		}

		fmt.Printf("setup complete: %s\n", repoURL)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(setupCmd)
}
