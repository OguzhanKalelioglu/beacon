package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/oguzhankalelioglu/beacon/internal/store"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all configured monitors",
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
		if len(monitors) == 0 {
			fmt.Println("no monitors configured — use `beacon add <name> <target>`")
			return nil
		}
		tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(tw, "ID\tNAME\tTYPE\tTARGET\tINTERVAL\tENABLED\tLAST\tLAST_CHECK")
		fmt.Fprintln(tw, "--\t----\t----\t------\t--------\t-------\t----\t----------")
		for _, m := range monitors {
			status, ms, _, checkedAt, _ := db.LatestCheck(m.ID)
			last := "—"
			if !checkedAt.IsZero() {
				last = fmt.Sprintf("%s (%dms)", status, ms)
			}
			en := "yes"
			if !m.Enabled {
				en = "no"
			}
			fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%ds\t%s\t%s\t%s\n",
				m.ID, m.Name, m.Type, m.Target, m.IntervalS, en, last,
				checkedAt.Format("2006-01-02 15:04:05"))
		}
		return tw.Flush()
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
