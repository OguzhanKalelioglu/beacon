package cmd

import (
	"fmt"

	"github.com/oguzhankalelioglu/beacon/internal/store"
	"github.com/spf13/cobra"
)

var addInterval int
var addType string

var addCmd = &cobra.Command{
	Use:   "add <name> <target>",
	Short: "Add a new monitor to the store",
	Long: `Add registers a new monitor with the given name and target.

Examples:
  beacon add api https://api.example.com/health
  beacon add db example.com:5432 --type tcp --interval 30`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		name, target := args[0], args[1]
		if addType == "" {
			addType = "http"
		}
		if addInterval <= 0 {
			addInterval = 60
		}
		path, err := defaultStorePath()
		if err != nil {
			return err
		}
		db, err := store.Open(path)
		if err != nil {
			return err
		}
		defer db.Close()

		id, err := db.AddMonitor(store.Monitor{
			Name:      name,
			Target:    target,
			Type:      addType,
			IntervalS: addInterval,
			Enabled:   true,
		})
		if err != nil {
			return fmt.Errorf("add monitor: %w", err)
		}
		fmt.Printf("✅ added monitor #%d  %s → %s (%s, every %ds)\n",
			id, name, target, addType, addInterval)
		return nil
	},
}

func init() {
	addCmd.Flags().IntVar(&addInterval, "interval", 60, "check interval in seconds")
	addCmd.Flags().StringVar(&addType, "type", "http", "check type: http | tcp | icmp")
	rootCmd.AddCommand(addCmd)
}
