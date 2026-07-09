// Package repodir implements the "config repo-dir" subcommand group.
package repodir

import "github.com/spf13/cobra"

// Cmd is the "config repo-dir" subcommand group.
var Cmd = &cobra.Command{
	Use:   "repo-dir",
	Short: "Manage watched repo directories",
	Long:  "Add, list, and remove watched directories whose immediate git-repo children are discovered live.",
}

func init() {
	Cmd.AddCommand(addCmd)
	Cmd.AddCommand(listCmd)
	Cmd.AddCommand(removeCmd)
}
