package cmd

import (
	"fmt"
	"time"
	"github.com/spf13/cobra"
	"internal.auto.framework/pkg/bench"
)

var benchCmd = &cobra.Command{ Use: "bench", Short: "Lightweight HTTP benchmark" }
var benchHttpCmd = &cobra.Command{
	Use: "http",
	Short: "Run HTTP load against a target",
	RunE: func(cmd *cobra.Command, args []string) error {
		target, _ := cmd.Flags().GetString("target")
		qps, _ := cmd.Flags().GetFloat64("qps")
		dur, _ := cmd.Flags().GetDuration("duration")
		res := bench.RunHTTP(target, qps, dur)
		fmt.Printf("Requests: %d  Success: %d  P95: %s  Errors: %d\n", res.Total, res.Success, res.P95, res.Errors)
		return nil
	},
}
func init() {
	rootCmd.AddCommand(benchCmd)
	benchCmd.AddCommand(benchHttpCmd)
	benchHttpCmd.Flags().String("target", "https://example.com", "Target URL")
	benchHttpCmd.Flags().Float64("qps", 10, "Requests per second")
	benchHttpCmd.Flags().Duration("duration", 10*time.Second, "Test duration")
}
