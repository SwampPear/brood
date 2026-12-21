package listeners

import (
	"net"

	"github.com/SwampPear/brood/brood/src/lib/users"
)

// One way into brood: a listener, with how it names the user behind each of its connections.
type Listener struct {
	net.Listener
	UserOf func(net.Conn) users.User
}
