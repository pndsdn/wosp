package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "wosp",
	Short: "VSCode workspaces manager",
	Run:   func(cmd *cobra.Command, args []string) { fmt.Println("Not implemented yet") },
}

func Execute() error {
	return rootCmd.Execute()
}
