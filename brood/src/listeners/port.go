// The local port, the way into brood for the user logged in on its own machine.

package listeners

import (
	"fmt"
	"net"

	"github.com/SwampPear/brood/brood/src/users"
)

// The local port brood listens on when no other is given.
const DefaultPort = 4100

// Listens on the local port, for the user logged in on this machine.
func OnPort(port int) (Listener, error) {
	listener, err := net.Listen("tcp", PortAddress(port))
	if err != nil {
		return Listener{}, err
	}

	return Listener{Listener: listener, UserOf: LocalUser}, nil
}

// Returns the local address for the port.
func PortAddress(port int) string {
	return fmt.Sprintf("127.0.0.1:%d", port)
}

// Treats whoever connects to the local port as the user logged in on this machine.
func LocalUser(net.Conn) users.User {
	return users.Local()
}
