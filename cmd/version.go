package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

const Version = "v0.1.0"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version number of kubetui",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("kubetui %s\n", Version)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}