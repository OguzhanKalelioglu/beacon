package cmd

import (
	"fmt"
	"strconv"

	"github.com/oguzhankalelioglu/beacon/internal/store"
	"github.com/spf13/cobra"
)

var removeCmd = &cobra.Command{
	Use:   "remove <id|name>",
	Short: "Remove a monitor by numeric ID or name",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		path, err := defaultStorePath()
		if err != nil {
			return err
		}
		db, err := store.Open(path)
		if err != nil {
			return err
		}
		defer db.Close()

		id, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			// fall back to name lookup
			monitors, lerr := db.ListMonitors()
			if lerr != nil {
				return lerr
			}
			for _, m := range monitors {
				if m.Name == args[0] {
					id = m.ID
					break
				}
			}
			if id == 0 {
				return fmt.Errorf("no monitor with name %q", args[0])
			}
		}
		if err := db.DeleteMonitor(id); err != nil {
			return err
		}
		fmt.Printf("🗑️  removed monitor #%d\n", id)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(removeCmd)
}
