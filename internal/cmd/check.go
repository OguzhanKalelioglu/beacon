package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/oguzhankalelioglu/beacon/internal/checker"
	"github.com/spf13/cobra"
)

var (
	checkJSON    bool
	checkTimeout int
	checkType    string
)

var checkCmd = &cobra.Command{
	Use:   "check <target>",
	Short: "Run a one-shot health check against a target",
	Long: `Check performs a single health check against the given target and
reports status, latency and up/down state.

Supported types:
  http  <url>             HTTP/HTTPS GET (default)
  tcp   <host:port>       TCP dial
  icmp  <host>            ICMP echo (ping)

Examples:
  beacon check https://example.com
  beacon check example.com:443 --type tcp
  beacon check 1.1.1.1 --type icmp
  beacon check https://api.example.com --type http --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		target := args[0]
		ctx := context.Background()

		var result checker.Result
		switch checkType {
		case "http":
			c := checker.NewHTTPChecker()
			c.Timeout = time.Duration(checkTimeout) * time.Second
			c.Client.Timeout = c.Timeout
			result = c.Check(ctx, target)
		case "tcp":
			c := checker.NewTCPChecker()
			c.Timeout = time.Duration(checkTimeout) * time.Second
			result = c.Check(ctx, target)
		case "icmp":
			c := checker.NewICMPChecker()
			c.Timeout = time.Duration(checkTimeout) * time.Second
			result = c.Check(ctx, target)
		default:
			return fmt.Errorf("unknown check type %q (expected http, tcp, icmp)", checkType)
		}

		if checkJSON {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(result)
		}

		emoji := "🟢"
		statusText := "UP"
		if result.Status == checker.StatusDown {
			emoji = "🔴"
			statusText = "DOWN"
		}
		fmt.Printf("%s %s  %s  (%s)\n", emoji, statusText, result.Target, checkType)
		if result.Code > 0 {
			fmt.Printf("   status_code : %d\n", result.Code)
		}
		fmt.Printf("   response_ms : %d\n", result.ResponseMs)
		if result.Error != "" {
			fmt.Printf("   error       : %s\n", result.Error)
		}
		fmt.Printf("   checked_at  : %s\n", result.CheckedAt.Format(time.RFC3339))

		if result.Status == checker.StatusDown {
			os.Exit(1)
		}
		return nil
	},
}

func init() {
	checkCmd.Flags().BoolVar(&checkJSON, "json", false, "output result as JSON")
	checkCmd.Flags().IntVar(&checkTimeout, "timeout", 10, "request timeout in seconds")
	checkCmd.Flags().StringVar(&checkType, "type", "http", "check type: http | tcp | icmp")
	rootCmd.AddCommand(checkCmd)
}
