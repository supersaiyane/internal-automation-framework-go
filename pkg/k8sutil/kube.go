
package k8sutil

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	policyv1 "k8s.io/api/policy/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/tools/remotecommand"
	metricsclient "k8s.io/metrics/pkg/client/clientset/versioned"
)

func KubeClient() (*kubernetes.Clientset, *rest.Config, error) {
	cfg, err := rest.InClusterConfig()
	if err != nil {
		kc := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
			&clientcmd.ClientConfigLoadingRules{},
			&clientcmd.ConfigOverrides{},
		)
		cfg, err = kc.ClientConfig()
		if err != nil { return nil, nil, err }
	}
	cs, err := kubernetes.NewForConfig(cfg)
	return cs, cfg, err
}

func MetricsClient(cfg *rest.Config) (*metricsclient.Clientset, error) {
	return metricsclient.NewForConfig(cfg)
}

func PrintJSON(v interface{}) error {
	b, _ := json.MarshalIndent(v, "", "  ")
	_, err := os.Stdout.Write(b)
	if err == nil { _, _ = os.Stdout.Write([]byte("\n")) }
	return err
}

func ExecInPod(cfg *rest.Config, cs *kubernetes.Clientset, namespace, pod, container string, cmd []string, stdin io.Reader, stdout, stderr io.Writer) error {
	req := cs.CoreV1().RESTClient().Post().
		Resource("pods").
		Name(pod).
		Namespace(namespace).
		SubResource("exec")
	option := &v1.PodExecOptions{
		Command:   cmd,
		Container: container,
		Stdin:     stdin != nil,
		Stdout:    stdout != nil,
		Stderr:    stderr != nil,
		TTY:       false,
	}
	req.VersionedParams(option, metav1.ParameterCodec)

	executor, err := remotecommand.NewSPDYExecutor(cfg, "POST", req.URL())
	if err != nil { return err }
	return executor.Stream(remotecommand.StreamOptions{
		Stdin:  stdin,
		Stdout: stdout,
		Stderr: stderr,
		Tty:    false,
	})
}

func TailLogs(cs *kubernetes.Clientset, namespace, pod, container string, since time.Duration, follow bool, out io.Writer) error {
	opts := &v1.PodLogOptions{
		Container: container,
		Follow:    follow,
	}
	if since > 0 {
		sec := int64(since.Seconds())
		opts.SinceSeconds = &sec
	}
	req := cs.CoreV1().Pods(namespace).GetLogs(pod, opts)
	rc, err := req.Stream(context.Background())
	if err != nil { return err }
	defer rc.Close()
	_, err = io.Copy(out, rc)
	return err
}

func Cordon(cs *kubernetes.Clientset, node string) error {
	patch := []byte(`{"spec":{"unschedulable":true}}`)
	_, err := cs.CoreV1().Nodes().Patch(context.Background(), node, types.StrategicMergePatchType, patch, metav1.PatchOptions{})
	return err
}

func Uncordon(cs *kubernetes.Clientset, node string) error {
	patch := []byte(`{"spec":{"unschedulable":false}}`)
	_, err := cs.CoreV1().Nodes().Patch(context.Background(), node, types.StrategicMergePatchType, patch, metav1.PatchOptions{})
	return err
}

func DrainNode(cs *kubernetes.Clientset, node string, force bool, grace int64, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	pods, err := cs.CoreV1().Pods("").List(ctx, metav1.ListOptions{FieldSelector: "spec.nodeName=" + node})
	if err != nil { return err }
	for _, p := range pods.Items {
		if isMirrorPod(&p) || isDaemonSetPod(&p) {
			continue
		}
		// Evict
		ev := &policyv1.Eviction{
			TypeMeta: metav1.TypeMeta{Kind: "Eviction", APIVersion: "policy/v1"},
			ObjectMeta: metav1.ObjectMeta{Name: p.Name, Namespace: p.Namespace},
			DeleteOptions: &metav1.DeleteOptions{GracePeriodSeconds: &grace},
		}
		if err := cs.CoreV1().Pods(p.Namespace).EvictV1(ctx, ev); err != nil {
			if force {
				_ = cs.CoreV1().Pods(p.Namespace).Delete(ctx, p.Name, metav1.DeleteOptions{GracePeriodSeconds: &grace})
			} else {
				return fmt.Errorf("evict %s/%s: %w", p.Namespace, p.Name, err)
			}
		}
	}
	return nil
}

func isMirrorPod(p *v1.Pod) bool {
	_, ok := p.Annotations[v1.MirrorPodAnnotationKey]
	return ok
}
func isDaemonSetPod(p *v1.Pod) bool {
	for _, or := range p.OwnerReferences {
		if or.Kind == "DaemonSet" { return true }
	}
	return false
}

func RestartBySelector(cs *kubernetes.Clientset, ns, selector string, grace int64) error {
	ctx := context.Background()
	pods, err := cs.CoreV1().Pods(ns).List(ctx, metav1.ListOptions{LabelSelector: selector})
	if err != nil { return err }
	if len(pods.Items) == 0 { return fmt.Errorf("no pods match selector %q", selector) }
	for _, p := range pods.Items {
		if err := cs.CoreV1().Pods(ns).Delete(ctx, p.Name, metav1.DeleteOptions{GracePeriodSeconds: &grace}); err != nil {
			return err
		}
	}
	return nil
}

func ScaleDeployment(cs *kubernetes.Clientset, ns, name string, replicas int32) error {
	ctx := context.Background()
	dep, err := cs.AppsV1().Deployments(ns).Get(ctx, name, metav1.GetOptions{})
	if err != nil { return err }
	dep.Spec.Replicas = &replicas
	_, err = cs.AppsV1().Deployments(ns).Update(ctx, dep, metav1.UpdateOptions{})
	return err
}

func PortForwardKubectl(ns, pod string, localPort, podPort int) error {
	cmd := exec.Command("kubectl", "port-forward", "-n", ns, "pod/"+pod, fmt.Sprintf("%d:%d", localPort, podPort))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func ServicePortsSummary(s v1.Service) string {
	parts := []string{}
	for _, p := range s.Spec.Ports {
		tgt := p.TargetPort
		var t string
		if tgt.Type == intstr.Int { t = fmt.Sprintf("%d", tgt.IntValue()) } else { t = tgt.String() }
		parts = append(parts, fmt.Sprintf("%s/%d->%s", string(p.Protocol), p.Port, t))
	}
	return strings.Join(parts, ", ")
}
