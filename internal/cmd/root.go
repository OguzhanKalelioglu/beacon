package cmd

import (
	"github.com/spf13/cobra"
)

const (
	Version    = "1.0.0"
	DBFilename = "data.db"
	AdminPort  = 7777
)

var rootCmd = &cobra.Command{
	Use:   "beacon",
	Short: "Zero-config, self-hosted uptime monitor",
	Long: `beacon is a single-binary uptime monitor for IT professionals,
DevOps engineers, and sysadmins who want to monitor their own infrastructure
without a 200MB Docker stack.

Running \'beacon start\' for the first time will scan your local ports,
discover running services, and begin monitoring them every 30 seconds.`,
	Version: Version,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(startCmd)
	rootCmd.AddCommand(addCmd)
	rootCmd.AddCommand(removeCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(discoverCmd)
}
