package pluginshim

import (
	"net/rpc"
	"github.com/hashicorp/go-plugin"
)

type Runner interface { Run(args map[string]string) (string, error) }

type runnerRPC struct{ client *rpc.Client }
func (c *runnerRPC) Run(args map[string]string) (string, error) { var resp string; err := c.client.Call("Plugin.Run", args, &resp); return resp, err }

var Handshake = plugin.HandshakeConfig{ ProtocolVersion: 1, MagicCookieKey: "IAF_PLUGIN", MagicCookieValue: "ok" }
var PluginMap = map[string]plugin.Plugin{ "runner": &RunnerPlugin{} }

type RunnerPlugin struct{ plugin.NetRPCUnsupportedPlugin }
func (RunnerPlugin) Client(b *plugin.MuxBroker, c *rpc.Client) (interface{}, error) { return &runnerRPC{client:c}, nil }
func (RunnerPlugin) Server(*plugin.MuxBroker) (interface{}, error) { return &RunnerRPCServer{Impl:nil}, nil }

type RunnerRPCServer struct{ Impl Runner }
func (s *RunnerRPCServer) Run(args map[string]string, resp *string) error { r, err := s.Impl.Run(args); *resp = r; return err }
