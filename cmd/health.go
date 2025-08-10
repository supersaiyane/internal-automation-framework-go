package cmd

import (
	"context"
	"fmt"
	"time"
	"github.com/spf13/cobra"
	"internal.auto.framework/pkg/health"
)

var healthCmd = &cobra.Command{ Use: "health", Short: "Health checks and probes (HTTP/TCP/DNS)" }
var healthCheckCmd = &cobra.Command{
	Use: "check",
	Short: "Run a simple HTTP GET check",
	RunE: func(cmd *cobra.Command, args []string) error {
		target, _ := cmd.Flags().GetString("target")
		timeout, _ := cmd.Flags().GetDuration("timeout")
		ctx, cancel := context.WithTimeout(context.Background(), timeout); defer cancel()
		code, latency, err := health.HTTPGet(ctx, target)
		if err != nil { return err }
		fmt.Printf("HTTP %d in %s for %s\n", code, latency, target)
		return nil
	},
}
func init() {
	rootCmd.AddCommand(healthCmd)
	healthCmd.AddCommand(healthCheckCmd)
	healthCheckCmd.Flags().String("target", "https://example.com", "HTTP URL to check")
	healthCheckCmd.Flags().Duration("timeout", 5*time.Second, "Request timeout")
}
