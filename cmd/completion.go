package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var completionCmd = &cobra.Command{
	Use:   "completion [bash|zsh|fish|powershell]",
	Short: "generate shell completion script",
	Long: `Generate shell completion script for notes.

To load completions:

Bash:
  $ notes completion bash > ~/.config/bash-completion/notes.sh
  $ source ~/.config/bash-completion/notes.sh

  # or inline
  $ eval "$(notes completion bash)"

Zsh:
  # If shell completion is not already enabled, enable it
  $ autoload -U compinit
  $ compinit

  # Load completion
  $ notes completion zsh > "${fpath[1]}/_notes"

Fish:
  $ notes completion fish | source

  # To load completions for each session, execute once:
  $ notes completion fish > ~/.config/fish/completions/notes.fish

PowerShell:
  PS> notes completion powershell | Out-String | Invoke-Expression

  # To load completions for every new session, add output to profile.`,
	DisableFlagsInUseLine: true,
	ValidArgs:             []string{"bash", "zsh", "fish", "powershell"},
	Args:                  cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
	RunE: func(cmd *cobra.Command, args []string) error {
		switch args[0] {
		case "bash":
			return cmd.Root().GenBashCompletionV2(os.Stdout, true)
		case "zsh":
			return cmd.Root().GenZshCompletion(os.Stdout)
		case "fish":
			return cmd.Root().GenFishCompletion(os.Stdout, true)
		case "powershell":
			return cmd.Root().GenPowerShellCompletionWithDesc(os.Stdout)
		default:
			return fmt.Errorf("unsupported shell: %s", args[0])
		}
	},
}

func init() {
	rootCmd.AddCommand(completionCmd)
}
