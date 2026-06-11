package cmd

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/oguzhankalelioglu/beacon/internal/checker"
	"github.com/oguzhankalelioglu/beacon/internal/store"
	"github.com/spf13/cobra"
)

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the monitoring daemon (runs in the foreground)",
	Long: `Start launches the monitoring loop. It reads all enabled monitors
from the SQLite store and runs each check on its configured interval.

Each check result is recorded to history and printed to stdout with an
emoji status indicator. Press Ctrl-C to stop.`,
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
			fmt.Println("no monitors configured — use `beacon add <name> <target>` first")
			return nil
		}

		fmt.Printf("🚦 beacon starting with %d monitor(s)\n", len(monitors))
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		var wg sync.WaitGroup
		for _, m := range monitors {
			if !m.Enabled {
				continue
			}
			wg.Add(1)
			go runMonitor(ctx, &wg, db, m)
		}
		wg.Wait()
		return nil
	},
}

func runMonitor(ctx context.Context, wg *sync.WaitGroup, db *store.Store, m store.Monitor) {
	defer wg.Done()
	interval := time.Duration(m.IntervalS) * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// run immediately, then on every tick
	runOne(ctx, db, m)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			runOne(ctx, db, m)
		}
	}
}

func runOne(ctx context.Context, db *store.Store, m store.Monitor) {
	timeout := 10 * time.Second
	var res checker.Result
	switch m.Type {
	case "tcp":
		c := checker.NewTCPChecker()
		c.Timeout = timeout
		res = c.Check(ctx, m.Target)
	case "icmp":
		c := checker.NewICMPChecker()
		c.Timeout = timeout
		res = c.Check(ctx, m.Target)
	default: // http
		c := checker.NewHTTPChecker()
		c.Timeout = timeout
		c.Client.Timeout = timeout
		res = c.Check(ctx, m.Target)
	}

	_ = db.RecordCheck(m.ID, string(res.Status), res.Code, res.ResponseMs, res.Error)

	emoji := "🟢"
	if res.Status == checker.StatusDown {
		emoji = "🔴"
	}
	extra := ""
	if res.Code > 0 {
		extra = fmt.Sprintf(" code=%d", res.Code)
	}
	errStr := ""
	if res.Error != "" {
		errStr = " err=" + res.Error
	}
	fmt.Printf("%s %s %s (%s)  %dms%s%s\n",
		emoji, time.Now().Format("15:04:05"), m.Name, m.Type,
		res.ResponseMs, extra, errStr)
}

func init() {
	rootCmd.AddCommand(startCmd)
}
