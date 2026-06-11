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
)

var checkCmd = &cobra.Command{
	Use:   "check <url>",
	Short: "Run a one-shot HTTP health check against a URL",
	Long: `Check performs a single HTTP/HTTPS request against the given URL and
reports the status code, response time, and up/down state.

Examples:
  beacon check https://example.com
  beacon check https://api.example.com/health --timeout 5
  beacon check https://example.com --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		target := args[0]
		c := checker.NewHTTPChecker()
		c.Timeout = time.Duration(checkTimeout) * time.Second
		c.Client.Timeout = c.Timeout

		ctx := context.Background()
		result := c.Check(ctx, target)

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
		fmt.Printf("%s %s  %s\n", emoji, statusText, result.Target)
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
	rootCmd.AddCommand(checkCmd)
}
