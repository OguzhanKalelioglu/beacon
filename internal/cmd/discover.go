package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var discoverCmd = &cobra.Command{
	Use:   "discover",
	Short: "Re-scan local ports and add new services to the monitor list",
	Long: `Beacon will probe common service ports (22, 80, 443, 3000, 4200,
5000, 5432, 6379, 8080, 8443) on localhost. For each open port, it will
attempt to identify the service (HTTP probe with known paths, banner
grabbing for TCP) and add it to the monitor list.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Fprintln(cmd.OutOrStdout(), "🔎 Local port discovery (v0.3 — not yet implemented)")
		fmt.Fprintln(cmd.OutOrStdout(), "Will probe: 22, 80, 443, 3000, 4200, 5000, 5432, 6379, 8080, 8443")
		return nil
	},
}
