// What every way into brood has in common: a listener that can name the user behind each connection.

package listeners

import (
	"net"

	"github.com/SwampPear/brood/brood/src/users"
)

// One way into brood: a listener, with how it names the user behind each of its connections.
type Listener struct {
	net.Listener
	UserOf func(net.Conn) users.User
}
