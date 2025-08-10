package cmd

import (
	"time"

	"github.com/spf13/cobra"
	"internal.auto.framework/pkg/load"
)

var loadCmd = &cobra.Command{
	Use:   "load",
	Short: "Synthetic load: HTTP patterns (steady/step/burst)",
}

var loadHttpCmd = &cobra.Command{
	Use:   "http",
	Short: "Drive HTTP load with patterns",
	RunE: func(cmd *cobra.Command, args []string) error {
		target, _ := cmd.Flags().GetString("target")
		pattern, _ := cmd.Flags().GetString("pattern")
		qps, _ := cmd.Flags().GetFloat64("qps")
		dur, _ := cmd.Flags().GetDuration("duration")
		step, _ := cmd.Flags().GetStringSlice("step-qps") // ✅ fixed
		burstEvery, _ := cmd.Flags().GetDuration("burst-every")
		burstMult, _ := cmd.Flags().GetFloat64("burst-multiplier")
		return load.RunHTTPPattern(target, pattern, qps, dur, step, burstEvery, burstMult)
	},
}

func init() {
	rootCmd.AddCommand(loadCmd)
	loadCmd.AddCommand(loadHttpCmd)

	loadHttpCmd.Flags().String("target", "https://example.com", "Target URL")
	loadHttpCmd.Flags().String("pattern", "steady", "steady|step|burst")
	loadHttpCmd.Flags().Float64("qps", 10, "Base QPS")
	loadHttpCmd.Flags().Duration("duration", 30*time.Second, "Total duration")
	loadHttpCmd.Flags().StringSlice("step-qps", []string{"10", "20", "50"}, "For pattern=step: QPS levels in order")
	loadHttpCmd.Flags().Duration("burst-every", 5*time.Second, "For pattern=burst: interval")
	loadHttpCmd.Flags().Float64("burst-multiplier", 3, "For pattern=burst: multiplier")
}
