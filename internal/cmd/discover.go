package cmd

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/oguzhankalelioglu/beacon/internal/discovery"
	"github.com/spf13/cobra"
)

var (
	discoverPorts    string
	discoverTimeout  int
	discoverInterval int
	discoverAdd      bool
)

var discoverCmd = &cobra.Command{
	Use:   "discover <host>",
	Short: "Scan a host for open TCP ports and optionally add them as monitors",
	Long: `Discover performs a parallel TCP connect scan against the given host
and prints any open ports. With --add, it registers each open port as a
TCP monitor in the SQLite store using the interval specified by
--interval (default 60 seconds).

Examples:
  beacon discover 192.168.1.1
  beacon discover example.com --ports 22,80,443
  beacon discover 10.0.0.5 --add --interval 30`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		host := args[0]
		ports := parsePortList(discoverPorts)
		timeout := time.Duration(discoverTimeout) * time.Second
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()

		fmt.Fprintf(os.Stderr, "🔍 scanning %s on %d port(s) (timeout %ds)...\n",
			host, len(ports), discoverTimeout)

		var results []discovery.Result
		results = discovery.Scan(ctx, host, ports, timeout, 100)
		sort.Slice(results, func(i, j int) bool {
			return results[i].Port < results[j].Port
		})

		if len(results) == 0 {
			fmt.Println("no open ports found")
			return nil
		}

		fmt.Printf("found %d open port(s) on %s\n", len(results), host)
		for _, r := range results {
			fmt.Println("  " + r.Format())
		}

		if !discoverAdd {
			return nil
		}

		// Persist each open port as a TCP monitor.
		path, err := defaultStorePath()
		if err != nil {
			return err
		}
		db, err := openStore(path)
		if err != nil {
			return err
		}
		defer db.Close()

		added := 0
		for _, r := range results {
			name := fmt.Sprintf("%s-%d", sanitizeName(host), r.Port)
			_, err := db.AddMonitor(monitorFromDiscovery(name, host, r.Port, discoverInterval))
			if err != nil {
				fmt.Fprintf(os.Stderr, "  ⚠️  skip %s: %v\n", name, err)
				continue
			}
			added++
		}
		fmt.Printf("✅ added %d monitor(s) — run `beacon start` to begin checking\n", added)
		return nil
	},
}

func parsePortList(s string) []int {
	if s == "" {
		return nil
	}
	var ports []int
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if n, err := strconv.Atoi(part); err == nil && n > 0 && n < 65536 {
			ports = append(ports, n)
		}
	}
	return ports
}

func sanitizeName(s string) string {
	r := strings.NewReplacer(".", "-", ":", "-", "/", "-")
	return r.Replace(s)
}

func init() {
	discoverCmd.Flags().StringVar(&discoverPorts, "ports", "",
		"comma-separated list of ports (default: common service ports)")
	discoverCmd.Flags().IntVar(&discoverTimeout, "timeout", 2, "per-port timeout in seconds")
	discoverCmd.Flags().IntVar(&discoverInterval, "interval", 60, "interval in seconds (only with --add)")
	discoverCmd.Flags().BoolVar(&discoverAdd, "add", false, "register discovered ports as TCP monitors")
	rootCmd.AddCommand(discoverCmd)
}
