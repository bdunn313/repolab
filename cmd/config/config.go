package config

import (
	"github.com/bdunn313/repolab/cmd/config/repo"
	"github.com/bdunn313/repolab/cmd/config/repodir"
	"github.com/spf13/cobra"
)

// Cmd is the "config" subcommand group.
var Cmd = &cobra.Command{
	Use:   "config",
	Short: "Manage repolab configuration",
	Long:  "View and modify repolab settings and registered repos.",
}

func init() {
	Cmd.AddCommand(showCmd)
	Cmd.AddCommand(setCmd)
	Cmd.AddCommand(repo.Cmd)
	Cmd.AddCommand(repodir.Cmd)
}
