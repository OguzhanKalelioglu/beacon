package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all configured monitors",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Fprintln(cmd.OutOrStdout(), "ID   NAME                 URL                       STATUS   LAST CHECK")
		fmt.Fprintln(cmd.OutOrStdout(), "--   -------------------   -----------------------   ------   ----------")
		fmt.Fprintln(cmd.OutOrStdout(), "(no monitors yet — run `beacon start` or `beacon add <url>`)")
		return nil
	},
}
