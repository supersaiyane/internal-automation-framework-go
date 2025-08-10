package cmd

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"
	"github.com/spf13/cobra"
	"internal.auto.framework/pkg/k8sutil"
	v1 "k8s.io/api/core/v1"
	apps "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"gopkg.in/yaml.v3"
	"path/filepath"
	"strings"
	"io/ioutil"
)

var k8sCmd = &cobra.Command{
	Use:   "k8s",
	Short: "Kubernetes: cluster-info, namespaces, nodes, pods, logs, exec, restart, events, top-*, services, deployments, cordon/drain/uncordon, scale, backup/restore, port-forward",
}

var outJSON bool

func init() {
	rootCmd.AddCommand(k8sCmd)
	k8sCmd.PersistentFlags().BoolVar(&outJSON, "json", false, "Output JSON where supported")

	k8sCmd.AddCommand(k8sNodesCmd, k8sPodsCmd)
	k8sCmd.AddCommand(k8sClusterInfoCmd, k8sNamespacesCmd)
	k8sCmd.AddCommand(k8sExecCmd, k8sLogsCmd, k8sRestartCmd, k8sPortForwardCmd)
	k8sCmd.AddCommand(k8sEventsCmd, k8sTopNodesCmd, k8sTopPodsCmd)
	k8sCmd.AddCommand(k8sDeploymentsCmd, k8sServicesCmd)
	k8sCmd.AddCommand(k8sCordonCmd, k8sUncordonCmd, k8sDrainCmd)
	k8sCmd.AddCommand(k8sScaleCmd)
	k8sCmd.AddCommand(k8sBackupCmd, k8sRestoreCmd)
}

var k8sNodesCmd = &cobra.Command{
	Use: "nodes",
	Short: "Check Ready status for nodes",
	RunE: func(cmd *cobra.Command, args []string) error {
		cs, _, err := k8sutil.KubeClient(); if err != nil { return err }
		list, err := cs.CoreV1().Nodes().List(context.Background(), metav1.ListOptions{}); if err != nil { return err }
		if outJSON { return k8sutil.PrintJSON(list.Items) }
		for _, n := range list.Items {
			ready := false
			for _, c := range n.Status.Conditions { if c.Type == v1.NodeReady && c.Status == v1.ConditionTrue { ready = true; break } }
			fmt.Printf("node=%s ready=%v\n", n.Name, ready)
		}
		return nil
	},
}
var k8sPodsCmd = &cobra.Command{
	Use: "pods",
	Short: "List Pods and Ready status by namespace/selector",
	RunE: func(cmd *cobra.Command, args []string) error {
		ns, _ := cmd.Flags().GetString("namespace"); sel, _ := cmd.Flags().GetString("selector")
		cs, _, err := k8sutil.KubeClient(); if err != nil { return err }
		list, err := cs.CoreV1().Pods(ns).List(context.Background(), metav1.ListOptions{LabelSelector: sel}); if err != nil { return err }
		if outJSON { return k8sutil.PrintJSON(list.Items) }
		for _, p := range list.Items {
			ready := false; for _, c := range p.Status.Conditions { if c.Type == v1.PodReady && c.Status == v1.ConditionTrue { ready = true } }
			fmt.Printf("pod=%s phase=%s ready=%v\n", p.Name, p.Status.Phase, ready)
		}
		return nil
	},
}
func init() { k8sPodsCmd.Flags().String("namespace", "default", "Namespace"); k8sPodsCmd.Flags().String("selector", "", "Label selector") }

var k8sClusterInfoCmd = &cobra.Command{
	Use: "cluster-info",
	Short: "Show cluster API server and version",
	RunE: func(cmd *cobra.Command, args []string) error {
		cs, cfg, err := k8sutil.KubeClient(); if err != nil { return err }
		ver, err := cs.Discovery().ServerVersion(); if err != nil { return err }
		info := map[string]string{"host": cfg.Host, "version": ver.GitVersion}
		if outJSON { return k8sutil.PrintJSON(info) }
		fmt.Printf("API: %s\nVersion: %s\n", info["host"], info["version"]); return nil
	},
}
var k8sNamespacesCmd = &cobra.Command{
	Use: "namespaces",
	Short: "List namespaces",
	RunE: func(cmd *cobra.Command, args []string) error {
		cs, _, err := k8sutil.KubeClient(); if err != nil { return err }
		list, err := cs.CoreV1().Namespaces().List(context.Background(), metav1.ListOptions{}); if err != nil { return err }
		if outJSON { return k8sutil.PrintJSON(list.Items) }
		for _, n := range list.Items { fmt.Println(n.Name) }
		return nil
	},
}

var k8sExecCmd = &cobra.Command{
	Use: "exec POD -- COMMAND [args...]",
	Short: "Exec a command in a pod (first container by default)",
	Args: cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		ns, _ := cmd.Flags().GetString("namespace"); container, _ := cmd.Flags().GetString("container")
		pod := args[0]; command := args[1:]
		cs, cfg, err := k8sutil.KubeClient(); if err != nil { return err }
		return k8sutil.ExecInPod(cfg, cs, ns, pod, container, command, os.Stdin, os.Stdout, os.Stderr)
	},
}
func init() { k8sExecCmd.Flags().String("namespace", "default", "Namespace"); k8sExecCmd.Flags().String("container", "", "Container") }

var k8sLogsCmd = &cobra.Command{
	Use: "logs POD",
	Short: "Tail logs from a pod/container",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ns, _ := cmd.Flags().GetString("namespace"); container, _ := cmd.Flags().GetString("container")
		since, _ := cmd.Flags().GetDuration("since"); follow, _ := cmd.Flags().GetBool("follow")
		pod := args[0]; cs, _, err := k8sutil.KubeClient(); if err != nil { return err }
		return k8sutil.TailLogs(cs, ns, pod, container, since, follow, os.Stdout)
	},
}
func init() { k8sLogsCmd.Flags().String("namespace", "default", "Namespace"); k8sLogsCmd.Flags().String("container", "", "Container"); k8sLogsCmd.Flags().Duration("since", 0, "Since"); k8sLogsCmd.Flags().Bool("follow", true, "Follow") }

var k8sRestartCmd = &cobra.Command{
	Use: "restart",
	Short: "Delete pods by selector to force restart",
	RunE: func(cmd *cobra.Command, args []string) error {
		ns, _ := cmd.Flags().GetString("namespace"); selector, _ := cmd.Flags().GetString("selector"); grace, _ := cmd.Flags().GetInt64("grace")
		cs, _, err := k8sutil.KubeClient(); if err != nil { return err }
		return k8sutil.RestartBySelector(cs, ns, selector, grace)
	},
}
func init() { k8sRestartCmd.Flags().String("namespace", "default", "Namespace"); k8sRestartCmd.Flags().String("selector", "", "Selector"); k8sRestartCmd.Flags().Int64("grace", 0, "Grace seconds") }

var k8sEventsCmd = &cobra.Command{
	Use: "events",
	Short: "Show recent events in a namespace",
	RunE: func(cmd *cobra.Command, args []string) error {
		ns, _ := cmd.Flags().GetString("namespace"); cs, _, err := k8sutil.KubeClient(); if err != nil { return err }
		list, err := cs.CoreV1().Events(ns).List(context.Background(), metav1.ListOptions{}); if err != nil { return err }
		if outJSON { return k8sutil.PrintJSON(list.Items) }
		for _, e := range list.Items { fmt.Printf("%s\t%s\t%s\n", e.LastTimestamp.Time.Format(time.RFC3339), e.InvolvedObject.Name, e.Message) }
		return nil
	},
}
func init() { k8sEventsCmd.Flags().String("namespace", "default", "Namespace") }

var k8sTopNodesCmd = &cobra.Command{
	Use: "top-nodes",
	Short: "Show CPU/memory usage for nodes (Metrics API)",
	RunE: func(cmd *cobra.Command, args []string) error {
		_, cfg, err := k8sutil.KubeClient(); if err != nil { return err }
		m, err := k8sutil.MetricsClient(cfg); if err != nil { return err }
		nms, err := m.MetricsV1beta1().NodeMetricses().List(context.Background(), metav1.ListOptions{}); if err != nil { return err }
		if outJSON { return k8sutil.PrintJSON(nms.Items) }
		for _, nm := range nms.Items { cpu := nm.Usage[v1.ResourceCPU]; mem := nm.Usage[v1.ResourceMemory]; fmt.Printf("%s\tCPU=%s\tMEM=%s\n", nm.Name, cpu.String(), mem.String()) }
		return nil
	},
}

var k8sTopPodsCmd = &cobra.Command{
	Use: "top-pods",
	Short: "Show CPU/memory usage for pods (Metrics API)",
	RunE: func(cmd *cobra.Command, args []string) error {
		ns, _ := cmd.Flags().GetString("namespace"); _, cfg, err := k8sutil.KubeClient(); if err != nil { return err }
		m, err := k8sutil.MetricsClient(cfg); if err != nil { return err }
		pms, err := m.MetricsV1beta1().PodMetricses(ns).List(context.Background(), metav1.ListOptions{}); if err != nil { return err }
		if outJSON { return k8sutil.PrintJSON(pms.Items) }
		for _, pm := range pms.Items { var cpuTot, memTot int64; for _, c := range pm.Containers { cpuTot += c.Usage.Cpu().MilliValue(); memTot += c.Usage.Memory().Value() }; fmt.Printf("%s\tCPU=%dm\tMEM=%d\n", pm.Name, cpuTot, memTot) }
		return nil
	},
}
func init() { k8sTopPodsCmd.Flags().String("namespace", "default", "Namespace") }

var k8sDeploymentsCmd = &cobra.Command{
	Use: "deployments",
	Short: "List deployments with replicas and readiness",
	RunE: func(cmd *cobra.Command, args []string) error {
		ns, _ := cmd.Flags().GetString("namespace"); cs, _, err := k8sutil.KubeClient(); if err != nil { return err }
		dps, err := cs.AppsV1().Deployments(ns).List(context.Background(), metav1.ListOptions{}); if err != nil { return err }
		if outJSON { return k8sutil.PrintJSON(dps.Items) }
		for _, d := range dps.Items { desired := int32(0); if d.Spec.Replicas != nil { desired = *d.Spec.Replicas }; fmt.Printf("%s\t%d/%d available\n", d.Name, d.Status.AvailableReplicas, desired) }
		return nil
	},
}
func init() { k8sDeploymentsCmd.Flags().String("namespace", "default", "Namespace") }

var k8sServicesCmd = &cobra.Command{
	Use: "services",
	Short: "List services with type and ports",
	RunE: func(cmd *cobra.Command, args []string) error {
		ns, _ := cmd.Flags().GetString("namespace"); cs, _, err := k8sutil.KubeClient(); if err != nil { return err }
		svcs, err := cs.CoreV1().Services(ns).List(context.Background(), metav1.ListOptions{}); if err != nil { return err }
		if outJSON { return k8sutil.PrintJSON(svcs.Items) }
		for _, s := range svcs.Items { fmt.Printf("%s\t%s\t%s\n", s.Name, s.Spec.Type, k8sutil.ServicePortsSummary(s)) }
		return nil
	},
}
func init() { k8sServicesCmd.Flags().String("namespace", "default", "Namespace") }

var k8sCordonCmd = &cobra.Command{
	Use: "cordon NODE",
	Short: "Mark node unschedulable",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cs, _, err := k8sutil.KubeClient(); if err != nil { return err }
		return k8sutil.Cordon(cs, args[0])
	},
}
var k8sUncordonCmd = &cobra.Command{
	Use: "uncordon NODE",
	Short: "Mark node schedulable",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cs, _, err := k8sutil.KubeClient(); if err != nil { return err }
		return k8sutil.Uncordon(cs, args[0])
	},
}
var k8sDrainCmd = &cobra.Command{
	Use: "drain NODE",
	Short: "Evict evictable pods from node (simplified drain)",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cs, _, err := k8sutil.KubeClient(); if err != nil { return err }
		grace, _ := cmd.Flags().GetInt64("grace"); force, _ := cmd.Flags().GetBool("force"); timeoutStr, _ := cmd.Flags().GetString("timeout")
		timeout, _ := time.ParseDuration(timeoutStr)
		return k8sutil.DrainNode(cs, args[0], force, grace, timeout)
	},
}
func init() { k8sDrainCmd.Flags().Int64("grace", 0, "Grace seconds"); k8sDrainCmd.Flags().Bool("force", true, "Force delete if eviction fails"); k8sDrainCmd.Flags().String("timeout", "2m", "Timeout") }

var k8sScaleCmd = &cobra.Command{
	Use: "scale DEPLOYMENT REPLICAS",
	Short: "Scale a deployment to N replicas",
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		ns, _ := cmd.Flags().GetString("namespace"); reps64, _ := strconv.ParseInt(args[1], 10, 32); reps := int32(reps64)
		cs, _, err := k8sutil.KubeClient(); if err != nil { return err }
		return k8sutil.ScaleDeployment(cs, ns, args[0], reps)
	},
}
func init() { k8sScaleCmd.Flags().String("namespace", "default", "Namespace") }

var k8sBackupCmd = &cobra.Command{
	Use: "backup DIR",
	Short: "Backup Deployments, Services, ConfigMaps, Secrets to a directory",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ns, _ := cmd.Flags().GetString("namespace"); return backupBasic(ns, args[0])
	},
}
var k8sRestoreCmd = &cobra.Command{
	Use: "restore DIR",
	Short: "Restore basic resources (Deployments/Services/ConfigMaps/Secrets) from directory",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ns, _ := cmd.Flags().GetString("namespace"); return restoreBasic(ns, args[0])
	},
}
func init() { k8sBackupCmd.Flags().String("namespace", "default", "Namespace"); k8sRestoreCmd.Flags().String("namespace", "default", "Namespace") }

var k8sPortForwardCmd = &cobra.Command{
	Use: "port-forward POD LOCAL_PORT:POD_PORT",
	Short: "Port forward using kubectl under the hood",
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		ns, _ := cmd.Flags().GetString("namespace"); pod := args[0]; ports := args[1]
		var lp, pp int; _, err := fmt.Sscanf(ports, "%d:%d", &lp, &pp); if err != nil { return err }
		return k8sutil.PortForwardKubectl(ns, pod, lp, pp)
	},
}
func init() { k8sPortForwardCmd.Flags().String("namespace", "default", "Namespace") }

// backup/restore helpers
func backupBasic(ns, dir string) error {
	cs, _, err := k8sutil.KubeClient(); if err != nil { return err }
	if err := os.MkdirAll(dir, 0o755); err != nil { return err }
	ctx := context.Background()
	dps, err := cs.AppsV1().Deployments(ns).List(ctx, metav1.ListOptions{}); if err != nil { return err }
	for _, d := range dps.Items { b, _ := yaml.Marshal(d); if err := os.WriteFile(filepath.Join(dir, "deploy-"+d.Name+".yaml"), b, 0o644); err != nil { return err } }
	svcs, err := cs.CoreV1().Services(ns).List(ctx, metav1.ListOptions{}); if err != nil { return err }
	for _, s := range svcs.Items { b, _ := yaml.Marshal(s); if err := os.WriteFile(filepath.Join(dir, "svc-"+s.Name+".yaml"), b, 0o644); err != nil { return err } }
	cms, err := cs.CoreV1().ConfigMaps(ns).List(ctx, metav1.ListOptions{}); if err != nil { return err }
	for _, cm := range cms.Items { b, _ := yaml.Marshal(cm); if err := os.WriteFile(filepath.Join(dir, "cm-"+cm.Name+".yaml"), b, 0o644); err != nil { return err } }
	secs, err := cs.CoreV1().Secrets(ns).List(ctx, metav1.ListOptions{}); if err != nil { return err }
	for _, s := range secs.Items { s.Data = nil; s.StringData = nil; b, _ := yaml.Marshal(s); if err := os.WriteFile(filepath.Join(dir, "secret-"+s.Name+".yaml"), b, 0o600); err != nil { return err } }
	return nil
}
func restoreBasic(ns, dir string) error {
	cs, _, err := k8sutil.KubeClient(); if err != nil { return err }
	entries, err := ioutil.ReadDir(dir); if err != nil { return err }
	ctx := context.Background()
	for _, e := range entries {
		if e.IsDir() { continue }
		b, err := os.ReadFile(filepath.Join(dir, e.Name())); if err != nil { return err }
		name := e.Name()
		switch {
		case strings.HasPrefix(name, "deploy-"):
			var d apps.Deployment; if err := yaml.Unmarshal(b, &d); err != nil { return err }
			d.Namespace = ns; if _, err := cs.AppsV1().Deployments(ns).Create(ctx, &d, metav1.CreateOptions{}); err != nil { _, err = cs.AppsV1().Deployments(ns).Update(ctx, &d, metav1.UpdateOptions{}) }
		case strings.HasPrefix(name, "svc-"):
			var s v1.Service; if err := yaml.Unmarshal(b, &s); err != nil { return err }
			s.Namespace = ns; if _, err := cs.CoreV1().Services(ns).Create(ctx, &s, metav1.CreateOptions{}); err != nil { _, err = cs.CoreV1().Services(ns).Update(ctx, &s, metav1.UpdateOptions{}) }
		case strings.HasPrefix(name, "cm-"):
			var cm v1.ConfigMap; if err := yaml.Unmarshal(b, &cm); err != nil { return err }
			cm.Namespace = ns; if _, err := cs.CoreV1().ConfigMaps(ns).Create(ctx, &cm, metav1.CreateOptions{}); err != nil { _, err = cs.CoreV1().ConfigMaps(ns).Update(ctx, &cm, metav1.UpdateOptions{}) }
		case strings.HasPrefix(name, "secret-"):
			var s v1.Secret; if err := yaml.Unmarshal(b, &s); err != nil { return err }
			s.Namespace = ns; if _, err := cs.CoreV1().Secrets(ns).Create(ctx, &s, metav1.CreateOptions{}); err != nil { _, err = cs.CoreV1().Secrets(ns).Update(ctx, &s, metav1.UpdateOptions{}) }
		}
		if err != nil { return err }
	}
	return nil
}
