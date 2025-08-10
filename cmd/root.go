package cmd

import (
	"fmt"
	"os"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"internal.auto.framework/pkg/telemetry"
	"internal.auto.framework/pkg/policy"
)

var (
	cfgFile string
	rootCmd = &cobra.Command{
		Use:   "iaf",
		Short: "Internal Automation Framework CLI",
		Long:  "Extensible automation CLI for SRE/Platform tasks (obs, reliability, availability, performance).",
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			// Telemetry
			if err := telemetry.Init(); err != nil { return err }
			// Policy gate (optional)
			if p, err := policy.Load("policy.yaml"); err == nil {
				subj := os.Getenv("IAF_SUBJECT")
				env := os.Getenv("IAF_ENV")
				if err := policy.Check(p, subj, env, cmd.CommandPath()); err != nil { return err }
			}
			return nil
		},
		PersistentPostRun: func(cmd *cobra.Command, args []string) { telemetry.Shutdown() },
	}
)

func Execute() {
	if err := rootCmd.Execute(); err != nil { fmt.Println(err); os.Exit(1) }
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default ./config.yaml)")
	rootCmd.PersistentFlags().String("otlp-endpoint", "", "OTLP collector endpoint, e.g. 0.0.0.0:4317")
	rootCmd.PersistentFlags().Bool("metrics", true, "Expose Prometheus metrics endpoint")
	rootCmd.PersistentFlags().Int("metrics-port", 9095, "Prometheus metrics HTTP port")
	_ = viper.BindPFlag("telemetry.otlp_endpoint", rootCmd.PersistentFlags().Lookup("otlp-endpoint"))
	_ = viper.BindPFlag("telemetry.prometheus.enabled", rootCmd.PersistentFlags().Lookup("metrics"))
	_ = viper.BindPFlag("telemetry.prometheus.port", rootCmd.PersistentFlags().Lookup("metrics-port"))
}

func initConfig() {
	if cfgFile != "" { viper.SetConfigFile(cfgFile) } else {
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
		viper.AddConfigPath(".")
	}
	viper.AutomaticEnv()
	_ = viper.ReadInConfig()
}
