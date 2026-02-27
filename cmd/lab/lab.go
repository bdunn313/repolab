package lab

import "github.com/spf13/cobra"

// Cmd is the "lab" subcommand group.
var Cmd = &cobra.Command{
	Use:   "lab",
	Short: "Manage labs",
	Long:  "Create, list, and tear down repolab environments.",
}

func init() {
	Cmd.AddCommand(createCmd)
	Cmd.AddCommand(listCmd)
	Cmd.AddCommand(teardownCmd)
	Cmd.AddCommand(addRepoCmd)
	Cmd.AddCommand(removeRepoCmd)
	Cmd.AddCommand(reposCmd)
}
