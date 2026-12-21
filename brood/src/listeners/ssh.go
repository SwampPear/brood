// Brood's SSH server, the way in for everyone else: it checks each user's key and hands the channels they forward to the api.

package listeners

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"time"

	"github.com/SwampPear/brood/brood/src/auth"
	"github.com/SwampPear/brood/brood/src/users"
	"golang.org/x/crypto/ssh"
)

const handshakeTimeout = 10 * time.Second

// Listens for SSH connections, and returns from Accept each channel a user forwards to the api.
type sshListener struct {
	net.Listener
	config   *ssh.ServerConfig
	forwards chan net.Conn
	closed   chan struct{}
	err      error
}

// One forwarded SSH channel to the api, with the user whose key opened it.
type sshForward struct {
	net.Conn
	user users.User
}

// Listens at the address for SSH connections from users whose key the users file links, keeping the server's own key at hostKeyPath.
func OnSSH(address, hostKeyPath string, usersFile auth.UsersFile) (Listener, error) {
	// load the server's key
	hostKey, err := auth.HostKey(hostKeyPath)
	if err != nil {
		return Listener{}, fmt.Errorf("brood could not use its SSH host key %s: %w", hostKeyPath, err)
	}

	// listen
	tcp, err := net.Listen("tcp", address)
	if err != nil {
		return Listener{}, err
	}

	// accept SSH connections in the background
	listener := &sshListener{
		Listener: tcp,
		config:   sshConfig(hostKey, usersFile),
		forwards: make(chan net.Conn),
		closed:   make(chan struct{}),
	}
	go listener.acceptEach()

	return Listener{Listener: listener, UserOf: sshUser}, nil
}

// Returns the config of an SSH server that lets in the users whose key the users file links.
func sshConfig(hostKey ssh.Signer, usersFile auth.UsersFile) *ssh.ServerConfig {
	config := &ssh.ServerConfig{
		PublicKeyCallback: func(_ ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			user, err := usersFile.UserOf(key)
			if err != nil {
				return nil, err
			}
			return &ssh.Permissions{Extensions: map[string]string{"user": user.Name}}, nil
		},
	}
	config.AddHostKey(hostKey)

	return config
}

// Serves each SSH connection until the listener closes or fails.
func (l *sshListener) acceptEach() {
	for {
		connection, err := l.Listener.Accept()

		// tell Accept and forward the listener is done
		if err != nil {
			l.err = err
			close(l.closed)
			return
		}

		go l.serve(connection)
	}
}

// Checks the connection's key, then forwards each channel it opens to the api and refuses anything else.
func (l *sshListener) serve(connection net.Conn) {
	// check the key, within the handshake timeout
	_ = connection.SetDeadline(time.Now().Add(handshakeTimeout))
	server, channels, requests, err := ssh.NewServerConn(connection, l.config)
	if err != nil {
		if !errors.Is(err, io.EOF) {
			log.Printf("brood refused an SSH connection: %v", err)
		}
		_ = connection.Close()
		return
	}
	_ = connection.SetDeadline(time.Time{})
	defer server.Close()

	// ignore requests outside a channel
	go ssh.DiscardRequests(requests)

	// forward each channel to the api as the key's user
	user, err := users.Named(server.Permissions.Extensions["user"])
	if err != nil {
		log.Printf("brood refused an SSH connection: %v", err)
		return
	}
	for newChannel := range channels {
		// refuse anything but a forward
		if newChannel.ChannelType() != "direct-tcpip" {
			_ = newChannel.Reject(ssh.Prohibited, "brood only forwards to its api: connect with ssh -N -L <port>:brood:80")
			continue
		}

		// accept the forward
		channel, channelRequests, err := newChannel.Accept()
		if err != nil {
			continue
		}
		go ssh.DiscardRequests(channelRequests)

		l.forward(sshForward{Conn: pipeTo(channel), user: user})
	}
}

// Hands the forward to Accept.
func (l *sshListener) forward(forward sshForward) {
	select {
	// Accept took it
	case l.forwards <- forward:

	// the listener is done, so nothing will take it
	case <-l.closed:
		_ = forward.Close()
	}
}

// Returns the next forward.
func (l *sshListener) Accept() (net.Conn, error) {
	select {
	// a user forwarded a channel
	case forward := <-l.forwards:
		return forward, nil

	// the listener closed or failed
	case <-l.closed:
		return nil, l.err
	}
}

// Returns a connection that reads and writes through to the SSH channel.
func pipeTo(channel ssh.Channel) net.Conn {
	// a pipe, since it has the deadlines http.Server needs
	near, far := net.Pipe()

	// copy channel to pipe
	go func() {
		_, _ = io.Copy(far, channel)
		_ = far.Close()
	}()

	// copy pipe to channel
	go func() {
		_, _ = io.Copy(channel, far)
		_ = channel.Close()
	}()

	return near
}

// Returns the user whose key opened a forward.
func sshUser(connection net.Conn) users.User {
	return connection.(sshForward).user
}
