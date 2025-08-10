package cmd

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
	"github.com/spf13/cobra"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/baggage"
	"go.opentelemetry.io/otel/trace"
)

var traceCmd = &cobra.Command{ Use: "trace", Short: "Generate trace sweeps to test sampling/baggage/concurrency" }
var traceSweepCmd = &cobra.Command{
	Use: "sweep",
	Short: "Emit spans concurrently for a duration",
	RunE: func(cmd *cobra.Command, args []string) error {
		conc, _ := cmd.Flags().GetInt("concurrency")
		dur, _ := cmd.Flags().GetDuration("duration")
		svc, _ := cmd.Flags().GetString("service-name")
		bag, _ := cmd.Flags().GetStringSlice("baggage")
		members := []baggage.Member{}
		for _, kv := range bag { parts := strings.SplitN(kv, "=", 2); if len(parts)==2 { m, _ := baggage.NewMember(parts[0], parts[1]); members = append(members, m) } }
		bg, _ := baggage.New(members...)
		ctx := baggage.ContextWithBaggage(context.Background(), bg)
		tr := otel.Tracer(svc)
		stop := time.After(dur)
		wg := sync.WaitGroup{}
		for i := 0; i < conc; i++ {
			wg.Add(1); go func(id int){ defer wg.Done(); for { select { case <-stop: return; default: _, span := tr.Start(ctx, "sweep.work", trace.WithAttributes(attribute.String("worker.id", strconv.Itoa(id)))); time.Sleep(10*time.Millisecond); span.End() } } }(i)
		}
		wg.Wait(); fmt.Println("trace sweep complete"); return nil
	},
}
func init() {
	rootCmd.AddCommand(traceCmd)
	traceCmd.AddCommand(traceSweepCmd)
	traceSweepCmd.Flags().Int("concurrency", 10, "Workers")
	traceSweepCmd.Flags().Duration("duration", 10*time.Second, "Duration")
	traceSweepCmd.Flags().String("service-name", "iaf-trace-sweep", "Tracer service name")
	traceSweepCmd.Flags().StringSlice("baggage", []string{}, "key=value")
}
