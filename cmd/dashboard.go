package cmd

import (
	"fmt"

	"kubetui/pkg/k8s"
	"kubetui/internal/tui"

	"github.com/spf13/cobra"
)

var dashboardCmd = &cobra.Command{
	Use:   "dashboard",
	Short: "Launch the kubetui dashboard",
	Long:  `Launch an interactive terminal dashboard for Kubernetes cluster management`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := k8s.NewClient()
		if err != nil {
			return fmt.Errorf("failed to create kubernetes client: %w", err)
		}

		return tui.RunDashboard(client)
	},
}

func init() {
	rootCmd.AddCommand(dashboardCmd)
}