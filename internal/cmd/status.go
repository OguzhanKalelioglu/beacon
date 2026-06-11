package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show current health snapshot of all monitors",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Fprintln(cmd.OutOrStdout(), "🔦 beacon status")
		fmt.Fprintln(cmd.OutOrStdout(), "All systems operational (no monitors configured yet)")
		return nil
	},
}
