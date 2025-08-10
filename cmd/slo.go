package cmd

import (
	"context"
	"fmt"
	"os"
	"time"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"internal.auto.framework/pkg/slo"
)

var sloCmd = &cobra.Command{ Use: "slo", Short: "Evaluate SLIs against SLOs (CI/CD gate)" }
var sloEvalCmd = &cobra.Command{
	Use: "eval",
	Short: "Evaluate and exit non-zero on failure",
	RunE: func(cmd *cobra.Command, args []string) error {
		source, _ := cmd.Flags().GetString("source")
		target := viper.GetFloat64("slo.target_success_rate")
		if tgt, _ := cmd.Flags().GetFloat64("target"); tgt > 0 { target = tgt }
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second); defer cancel()
		res, err := slo.Evaluate(ctx, source, target); if err != nil { return err }
		fmt.Printf("SLO gate: success_rate=%.5f target=%.5f source=%s -> %v\n", res.SuccessRate, res.Target, res.Detail, res.Passed)
		if !res.Passed { os.Exit(2) }
		return nil
	},
}
func init() {
	rootCmd.AddCommand(sloCmd)
	sloCmd.AddCommand(sloEvalCmd)
	sloEvalCmd.Flags().String("source", "file://sli.yaml", "file://path.yaml or prom://host:9090?success=<q>&total=<q>")
	sloEvalCmd.Flags().Float64("target", 0, "Override target success rate (0..1)")
}
