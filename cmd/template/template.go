package template

import "github.com/spf13/cobra"

// Cmd is the "template" subcommand group.
var Cmd = &cobra.Command{
	Use:   "template",
	Short: "Manage lab templates",
	Long:  "List and preview available lab templates.",
}

func init() {
	Cmd.AddCommand(listCmd)
	Cmd.AddCommand(previewCmd)
	Cmd.AddCommand(newCmd)
}
