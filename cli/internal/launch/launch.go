// Package launch starts the backend and the site the way make dev does, each in a process group of its own.
package launch

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os/exec"
	"syscall"
	"time"
)

func FreePort() (int, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port, nil
}

type Process struct {
	Name   string
	cmd    *exec.Cmd
	exited chan error
}

func Start(name, dir string, env []string, output io.Writer, command string, args ...string) (*Process, error) {
	cmd := exec.Command(command, args...)
	cmd.Dir = dir
	cmd.Env = env
	cmd.Stdout = output
	cmd.Stderr = output
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("%s would not start: %w", name, err)
	}
	process := &Process{Name: name, cmd: cmd, exited: make(chan error, 1)}
	go func() { process.exited <- cmd.Wait() }()
	return process, nil
}

func (process *Process) Exited() <-chan error {
	return process.exited
}

func (process *Process) Stop() {
	syscall.Kill(-process.cmd.Process.Pid, syscall.SIGTERM)
}

func WaitUntilAnswers(ctx context.Context, url string) error {
	client := http.Client{Timeout: 2 * time.Second}
	for {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return err
		}
		if response, err := client.Do(request); err == nil {
			response.Body.Close()
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("%s did not answer: %w", url, ctx.Err())
		case <-time.After(250 * time.Millisecond):
		}
	}
}
