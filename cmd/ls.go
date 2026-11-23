package cmd

import (
	"github.com/pndsdn/wosp/internal/cli"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(listWorkspacesCmd)
}

var listWorkspacesCmd = &cobra.Command{
	Use:   "ls",
	Short: "List workspaces",
	Run:   listWorkspaces,
}

func listWorkspaces(cmd *cobra.Command, args []string) {
	cli.ListWorkspaces(args)
}
