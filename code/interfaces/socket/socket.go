package socket

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/SwampPear/brood/code/app"
	"github.com/SwampPear/brood/code/auth"
	"github.com/SwampPear/brood/code/interfaces/api"
)

const (
	introductionTimeout = 5 * time.Second
	ownerOnly           = 0o600
)

// introducedConnection is a socket connection with the caller it introduced itself as.
type introducedConnection struct {
	net.Conn
	caller auth.Caller
}

// introducedListener hands out only connections that have said who is calling.
type introducedListener struct {
	net.Listener
	introduced chan net.Conn
	failed     chan error
	closed     chan struct{}
	closeOnce  sync.Once
}

// acceptEach accepts connections and reads each one's introduction in the background.
func (l *introducedListener) acceptEach() {
	for {
		connection, err := l.Listener.Accept()
		if err != nil {
			l.failed <- err
			return
		}
		go l.introduce(connection)
	}
}

// introduce reads who is calling and hands the connection to Accept, or drops it.
func (l *introducedListener) introduce(connection net.Conn) {
	_ = connection.SetReadDeadline(time.Now().Add(introductionTimeout))
	caller, err := readIntroduction(connection)
	if err != nil {
		if !errors.Is(err, io.EOF) {
			log.Printf("brood refused a connection: %v", err)
		}
		_ = connection.Close()
		return
	}
	_ = connection.SetReadDeadline(time.Time{})
	select {
	case l.introduced <- introducedConnection{Conn: connection, caller: caller}:
	case <-l.closed:
		_ = connection.Close()
	}
}

// Accept returns the next connection that has said who is calling.
func (l *introducedListener) Accept() (net.Conn, error) {
	select {
	case connection := <-l.introduced:
		return connection, nil
	case err := <-l.failed:
		return nil, err
	}
}

// Close stops accepting and drops connections still waiting for Accept.
func (l *introducedListener) Close() error {
	l.closeOnce.Do(func() { close(l.closed) })
	return l.Listener.Close()
}

// callerOf returns the caller a connection introduced itself as.
func callerOf(connection net.Conn) auth.Caller {
	return connection.(introducedConnection).caller
}

// claim takes the socket path, refusing one another brood is serving on, and makes it owner-only.
func claim(path string) (net.Listener, error) {
	if connection, err := net.Dial("unix", path); err == nil {
		_ = connection.Close()
		return nil, fmt.Errorf("brood is already serving on %s", path)
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	listener, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(path, ownerOnly); err != nil {
		_ = listener.Close()
		return nil, err
	}
	return listener, nil
}

// Listen listens on the socket for connections that say who is calling before speaking HTTP.
func Listen(path string) (net.Listener, error) {
	listener, err := claim(path)
	if err != nil {
		return nil, err
	}
	introduced := &introducedListener{
		Listener:   listener,
		introduced: make(chan net.Conn),
		failed:     make(chan error, 1),
		closed:     make(chan struct{}),
	}
	go introduced.acceptEach()
	return introduced, nil
}

// Server builds the HTTP server for the socket, with each request attributed to its caller.
func Server(a *app.App) *http.Server {
	return api.Server(a, callerOf)
}

// Bridge connects input and output to brood's socket as the caller, until brood closes the connection.
func Bridge(caller auth.Caller, path string, input io.Reader, output io.Writer) error {
	connection, err := net.Dial("unix", path)
	if err != nil {
		return err
	}
	defer connection.Close()
	if err := introduce(connection, caller); err != nil {
		return err
	}
	go func() { _, _ = io.Copy(connection, input) }()
	_, err = io.Copy(output, connection)
	return err
}
