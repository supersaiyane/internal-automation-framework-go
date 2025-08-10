package cmd

import (
	"context"
	"fmt"
	"math/rand"
	"os/exec"
	"time"
	"github.com/spf13/cobra"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"internal.auto.framework/pkg/k8sutil"
)

var chaosCmd = &cobra.Command{ Use: "chaos", Short: "Chaos hooks: exec, netem, k8s pod kill" }
var chaosExecCmd = &cobra.Command{
	Use: "exec",
	Short: "Run a fault command (returns exit code)",
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 { return fmt.Errorf("provide a command to exec") }
		c := exec.Command(args[0], args[1:]...)
		c.Stdout = cmd.OutOrStdout(); c.Stderr = cmd.ErrOrStderr(); return c.Run()
	},
}
var chaosNetemDelayCmd = &cobra.Command{
	Use: "netem-delay",
	Short: "Inject latency using `tc` netem (requires root)",
	RunE: func(cmd *cobra.Command, args []string) error {
		iface, _ := cmd.Flags().GetString("interface"); latency, _ := cmd.Flags().GetString("latency"); dur, _ := cmd.Flags().GetDuration("duration")
		add := exec.Command("tc", "qdisc", "add", "dev", iface, "root", "netem", "delay", latency)
		rem := exec.Command("tc", "qdisc", "del", "dev", iface, "root", "netem")
		if err := add.Run(); err != nil { return err }
		time.Sleep(dur); _ = rem.Run(); return nil
	},
}
var chaosK8sKillPodCmd = &cobra.Command{
	Use: "k8s-kill-pod",
	Short: "Randomly delete a pod by selector",
	RunE: func(cmd *cobra.Command, args []string) error {
		ns, _ := cmd.Flags().GetString("namespace"); sel, _ := cmd.Flags().GetString("selector"); grace, _ := cmd.Flags().GetInt64("grace")
		cs, _, err := k8sutil.KubeClient(); if err != nil { return err }
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second); defer cancel()
		pods, err := cs.CoreV1().Pods(ns).List(ctx, metav1.ListOptions{LabelSelector: sel}); if err != nil { return err }
		if len(pods.Items)==0 { return fmt.Errorf("no pods for %q", sel) }
		p := pods.Items[rand.Intn(len(pods.Items))]; fmt.Printf("deleting pod: %s\n", p.Name)
		return cs.CoreV1().Pods(ns).Delete(ctx, p.Name, metav1.DeleteOptions{GracePeriodSeconds: &grace})
	},
}
func init() {
	rootCmd.AddCommand(chaosCmd)
	chaosCmd.AddCommand(chaosExecCmd, chaosNetemDelayCmd, chaosK8sKillPodCmd)
	chaosNetemDelayCmd.Flags().String("interface", "eth0", "Interface")
	chaosNetemDelayCmd.Flags().String("latency", "100ms", "Latency")
	chaosNetemDelayCmd.Flags().Duration("duration", 10*time.Second, "Duration")
	chaosK8sKillPodCmd.Flags().String("namespace", "default", "Namespace")
	chaosK8sKillPodCmd.Flags().String("selector", "", "Label selector")
	chaosK8sKillPodCmd.Flags().Int64("grace", 0, "Grace seconds")
}
