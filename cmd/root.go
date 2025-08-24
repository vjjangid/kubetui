package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "kubetui",
	Short: "A terminal-based UI for Kubernetes operations",
	Long: `kubetui is a cross-platform CLI tool that provides a terminal-based interface
for interacting with Kubernetes clusters, similar to the Kubernetes dashboard
but directly in your command line.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Welcome to kubetui! Use 'kubetui --help' for available commands.")
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.CompletionOptions.DisableDefaultCmd = true
}