package transport

import (
	"fmt"
	"net"

	"github.com/SwampPear/brood/code/auth"
)

// DefaultPort is the local port brood listens on when no other is given.
const DefaultPort = 4100

// ListenOnPort listens on 127.0.0.1 at the port.
func ListenOnPort(port int) (net.Listener, error) {
	return net.Listen("tcp", PortAddress(port))
}

// PortAddress returns the local address for the port.
func PortAddress(port int) string {
	return fmt.Sprintf("127.0.0.1:%d", port)
}

// OwnerOfEveryConnection treats whoever connects as the owner, for the local port.
func OwnerOfEveryConnection(net.Conn) auth.Caller {
	return auth.Owner()
}
