package repo

import "github.com/spf13/cobra"

// Cmd is the "config repo" subcommand group.
var Cmd = &cobra.Command{
	Use:   "repo",
	Short: "Manage registered repos",
	Long:  "Add, list, and remove repos from the global registry.",
}

func init() {
	Cmd.AddCommand(addCmd)
	Cmd.AddCommand(listCmd)
	Cmd.AddCommand(removeCmd)
}
