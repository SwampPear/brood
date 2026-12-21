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
	"github.com/SwampPear/brood/code/interfaces/httpapi"
)

const (
	introductionTimeout = 5 * time.Second
	ownerOnly           = 0o600
)

type introducedConnection struct {
	net.Conn
	caller auth.Caller
}

type introducedListener struct {
	net.Listener
	introduced chan net.Conn
	failed     chan error
	closed     chan struct{}
	closeOnce  sync.Once
}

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

func (l *introducedListener) introduce(connection net.Conn) {
	_ = connection.SetReadDeadline(time.Now().Add(introductionTimeout))
	caller, err := auth.ReadIntroduction(connection)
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

func (l *introducedListener) Accept() (net.Conn, error) {
	select {
	case connection := <-l.introduced:
		return connection, nil
	case err := <-l.failed:
		return nil, err
	}
}

func (l *introducedListener) Close() error {
	l.closeOnce.Do(func() { close(l.closed) })
	return l.Listener.Close()
}

func callerOf(connection net.Conn) auth.Caller {
	return connection.(introducedConnection).caller
}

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

func Server(a *app.App) *http.Server {
	return httpapi.Server(a, callerOf)
}

func Bridge(caller auth.Caller, path string, input io.Reader, output io.Writer) error {
	connection, err := net.Dial("unix", path)
	if err != nil {
		return err
	}
	defer connection.Close()
	if err := auth.Introduce(connection, caller); err != nil {
		return err
	}
	go func() { _, _ = io.Copy(connection, input) }()
	_, err = io.Copy(output, connection)
	return err
}
