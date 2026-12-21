package transport

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"sync"
	"time"

	"github.com/SwampPear/brood/code/auth"
	"golang.org/x/crypto/ssh"
)

const (
	handshakeTimeout = 10 * time.Second
	hostKeyFileMode  = 0o600
	userExtension    = "brood-user"
)

// sshConnection is one forwarded SSH channel to the api, with the user whose key opened it.
type sshConnection struct {
	net.Conn
	user auth.User
}

// sshListener hands out each forwarded channel of each SSH connection as a connection to the api.
type sshListener struct {
	net.Listener
	config    *ssh.ServerConfig
	forwarded chan net.Conn
	failed    chan error
	closed    chan struct{}
	closeOnce sync.Once
}

// ListenOnSSH listens at the address for SSH connections from users whose key the users file links, keeping the server's own key at hostKeyPath.
func ListenOnSSH(address, hostKeyPath string, users auth.Users) (net.Listener, error) {
	hostKey, err := loadOrCreateHostKey(hostKeyPath)
	if err != nil {
		return nil, fmt.Errorf("brood could not use its SSH host key %s: %w", hostKeyPath, err)
	}
	config := &ssh.ServerConfig{
		PublicKeyCallback: func(_ ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			user, err := users.UserOf(key)
			if err != nil {
				return nil, err
			}
			return &ssh.Permissions{Extensions: map[string]string{userExtension: user.Name()}}, nil
		},
	}
	config.AddHostKey(hostKey)
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return nil, err
	}
	forwarding := &sshListener{
		Listener:  listener,
		config:    config,
		forwarded: make(chan net.Conn),
		failed:    make(chan error, 1),
		closed:    make(chan struct{}),
	}
	go forwarding.acceptEach()
	return forwarding, nil
}

// SSHUser returns the user whose key opened a forwarded SSH channel.
func SSHUser(connection net.Conn) auth.User {
	return connection.(sshConnection).user
}

// acceptEach accepts TCP connections and runs each one's SSH session in the background.
func (l *sshListener) acceptEach() {
	for {
		connection, err := l.Listener.Accept()
		if err != nil {
			l.failed <- err
			return
		}
		go l.serveSSH(connection)
	}
}

// serveSSH checks the connection's key, then forwards each channel it opens to the api and refuses anything else.
func (l *sshListener) serveSSH(connection net.Conn) {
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
	user, err := auth.Named(server.Permissions.Extensions[userExtension])
	if err != nil {
		log.Printf("brood refused an SSH connection: %v", err)
		return
	}
	go ssh.DiscardRequests(requests)
	for newChannel := range channels {
		if newChannel.ChannelType() != "direct-tcpip" {
			_ = newChannel.Reject(ssh.Prohibited, "brood only forwards to its api: connect with ssh -N -L <port>:brood:80")
			continue
		}
		channel, channelRequests, err := newChannel.Accept()
		if err != nil {
			continue
		}
		go ssh.DiscardRequests(channelRequests)
		l.forward(channel, user)
	}
}

// forward hands the api one end of a pipe and copies the channel through the other, since a pipe has the deadlines http.Server needs.
func (l *sshListener) forward(channel ssh.Channel, user auth.User) {
	apiSide, channelSide := net.Pipe()
	go func() {
		_, _ = io.Copy(channelSide, channel)
		_ = channelSide.Close()
	}()
	go func() {
		_, _ = io.Copy(channel, channelSide)
		_ = channel.Close()
	}()
	select {
	case l.forwarded <- sshConnection{Conn: apiSide, user: user}:
	case <-l.closed:
		_ = apiSide.Close()
	}
}

// Accept returns the next forwarded channel as a connection to the api.
func (l *sshListener) Accept() (net.Conn, error) {
	select {
	case connection := <-l.forwarded:
		return connection, nil
	case err := <-l.failed:
		return nil, err
	}
}

// Close stops accepting and drops channels still waiting for Accept.
func (l *sshListener) Close() error {
	l.closeOnce.Do(func() { close(l.closed) })
	return l.Listener.Close()
}

// loadOrCreateHostKey reads the server's SSH key from the path, creating it the first time.
func loadOrCreateHostKey(path string) (ssh.Signer, error) {
	content, err := os.ReadFile(path)
	if err == nil {
		return ssh.ParsePrivateKey(content)
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	block, err := ssh.MarshalPrivateKey(private, "brood host key")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, pem.EncodeToMemory(block), hostKeyFileMode); err != nil {
		return nil, err
	}
	return ssh.NewSignerFromKey(private)
}
