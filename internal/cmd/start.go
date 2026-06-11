package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the monitoring daemon",
	Long: `Start the beacon monitoring daemon. On first run, beacon will
enter discovery mode: scan your local ports, identify running services
(80, 443, 3000, 4200, 5000, 5432, 6379, 8080, 8443, etc.), and begin
monitoring them every 30 seconds.

The status page is served at http://localhost:7777 by default.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		fmt.Fprintln(out, "🔦 beacon v"+Version+" — zero-config uptime monitor")
		fmt.Fprintln(out)
		fmt.Fprintln(out, "⚠️  v0.1 is under active development. Starting in stub mode.")
		fmt.Fprintln(out, "    Roadmap: HTTP checker → TCP/ICMP → discovery → status page → alerts")
		fmt.Fprintln(out)
		fmt.Fprintln(out, "Next: open cmd/start.go and wire up the monitor loop.")
		_ = os.Stdout.Sync()
		return nil
	},
}
