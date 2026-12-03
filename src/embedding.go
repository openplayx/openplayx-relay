package relay

import (
	"context"
	frpclient "github.com/fatedier/frp/client"
	"github.com/sagernet/sing-box/option"
	"io"
	"net"
)

const SingBoxVersion = singBoxVersion
const FRPVersion = frpVersion

// Generic primitives used by external hosts of the standalone transport core.
var AtomicWrite = atomicWrite
var ParseUUID = parseUUID
var NewUUID = newUUID
var FRPServerConfig = frpServerConfig
var FRPClientConfig = frpClientConfig
var InitializeFRPLogging = initializeFRPLogging
var Splice = splice
var NewConnListener = newConnListener

func ReplayConnection(conn net.Conn, reader io.Reader) net.Conn {
	return &prefixConn{Conn: conn, reader: reader}
}
func SingBoxOptions(data []byte) (context.Context, option.Options, error) {
	return singBoxOptions(data)
}

// Store access remains validated by the same standalone configuration rules.
func (s *Store) File(name string) string { return s.file(name) }
func (s *Store) Blank() map[string]any   { return s.blank() }
func (s *Store) Save(value, expected, secrets any) (map[string]any, error) {
	return s.save(value, expected, secrets)
}
func (s *Store) Apply(expected any, controller Controller) (map[string]any, error) {
	return s.apply(expected, controller)
}
func (s *Store) Secrets() (map[string]any, error)                { return s.secrets() }
func (s *Store) Plan(cfg, secrets map[string]any) (*Plan, error) { return s.plan(cfg, secrets) }
func (r *Runtime) ConnectorService() *frpclient.Service {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.frpc
}
