package cmd

import (
	"fmt"

	"github.com/oguzhankalelioglu/beacon/internal/store"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show a quick summary of monitor health",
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

		monitors, err := db.ListMonitors()
		if err != nil {
			return err
		}
		up, down, never := 0, 0, 0
		for _, m := range monitors {
			s, _, _, t, _ := db.LatestCheck(m.ID)
			switch s {
			case "up":
				up++
			case "down":
				down++
			default:
				if t.IsZero() {
					never++
				}
			}
		}
		fmt.Printf("🟢 up:   %d\n🔴 down: %d\n⚪ never: %d\n📊 total: %d\n",
			up, down, never, len(monitors))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
}
