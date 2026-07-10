package cmd

import (
	"os"

	cmdconfig "github.com/bdunn313/repolab/cmd/config"
	"github.com/bdunn313/repolab/cmd/template"
	"github.com/spf13/cobra"
)

var version = "dev"

var rootCmd = &cobra.Command{
	Use:   "repolab",
	Short: "Spin up isolated multi-repo lab environments",
	Long: `repolab creates ephemeral lab environments for multi-repo work
with AI code assistants. Labs are template-driven and backed by git worktrees.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Version = version
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(createCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(teardownCmd)
	rootCmd.AddCommand(addRepoCmd)
	rootCmd.AddCommand(removeRepoCmd)
	rootCmd.AddCommand(reposCmd)
	rootCmd.AddCommand(template.Cmd)
	rootCmd.AddCommand(cmdconfig.Cmd)
}
