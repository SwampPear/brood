package transport

import (
	"fmt"
	"net"

	"github.com/SwampPear/brood/brood/src/auth"
)

// The local port brood listens on when no other is given.
const DefaultPort = 4100

// Listens on 127.0.0.1 at the port.
func ListenOnPort(port int) (net.Listener, error) {
	return net.Listen("tcp", PortAddress(port))
}

// Returns the local address for the port.
func PortAddress(port int) string {
	return fmt.Sprintf("127.0.0.1:%d", port)
}

// Treats whoever connects to the local port as the user logged in on this machine.
func LocalUser(net.Conn) auth.User {
	return auth.Local()
}
