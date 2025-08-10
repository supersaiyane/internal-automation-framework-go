package cmd

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"github.com/spf13/cobra"
	"github.com/hashicorp/go-plugin"
	"internal.auto.framework/pkg/pluginshim"
)

var pluginCmd = &cobra.Command{ Use: "plugin", Short: "Discover and run external plugins" }
var pluginRunCmd = &cobra.Command{
	Use: "run",
	Short: "Run a plugin by name",
	RunE: func(cmd *cobra.Command, args []string) error {
		name, _ := cmd.Flags().GetString("name")
		path := filepath.Join("plugins", "bin", name)
		client := plugin.NewClient(&plugin.ClientConfig{ HandshakeConfig: pluginshim.Handshake, Plugins: pluginshim.PluginMap, Cmd: exec.Command(path) })
		defer client.Kill()
		rpcClient, err := client.Client(); if err != nil { return err }
		raw, err := rpcClient.Dispense("runner"); if err != nil { return err }
		runner := raw.(pluginshim.Runner)
		msg, err := runner.Run(map[string]string{"hello":"world"}); if err != nil { return err }
		fmt.Println(msg); return nil
	},
}
func init() { rootCmd.AddCommand(pluginCmd); pluginCmd.AddCommand(pluginRunCmd); pluginRunCmd.Flags().String("name", "example", "Plugin name") }
