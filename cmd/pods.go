package cmd

import (
	"fmt"

	"kubetui/pkg/k8s"
	"kubetui/internal/tui"

	"github.com/spf13/cobra"
)

var podsCmd = &cobra.Command{
	Use:   "pods",
	Short: "View and manage pods",
	Long:  `Display pods in an interactive terminal interface`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := k8s.NewClient()
		if err != nil {
			return fmt.Errorf("failed to create kubernetes client: %w", err)
		}

		namespace, _ := cmd.Flags().GetString("namespace")
		if namespace == "" {
			namespace = "default"
		}

		return tui.RunPodsView(client, namespace)
	},
}

func init() {
	rootCmd.AddCommand(podsCmd)
	podsCmd.Flags().StringP("namespace", "n", "", "Kubernetes namespace (default: default)")
}