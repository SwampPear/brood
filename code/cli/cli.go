package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/SwampPear/brood/code/api"
	"github.com/SwampPear/brood/code/app"
	"github.com/SwampPear/brood/code/auth"
	"github.com/SwampPear/brood/code/transport"
)

const (
	usage = `Usage: brood <command> [options]

Commands:
  serve    Run brood, reachable over http at /api
             --port <port>    listen on 127.0.0.1:<port> (default 4100)
             --socket <path>  listen on this Unix socket instead, for callers that come through bridge
  status   Print the running brood's status
             --port <port>    the port brood listens on (default 4100)
  bridge   Connect stdin and stdout to brood's socket as a named caller; sshd runs this for each key
             --as <name>      the caller's name, from their line in authorized_keys
             --socket <path>  the socket brood serve --socket listens on
  help     Print this`
	statusTimeout = 5 * time.Second
)

// untilInterrupted returns a context cancelled on Ctrl-C or SIGTERM.
func untilInterrupted() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}

// newFlags creates a command's flag set that reports errors without printing Go's default usage.
func newFlags(command string) *flag.FlagSet {
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	return flags
}

// serve runs brood on the local port, or on a Unix socket with --socket.
func serve(arguments []string, stdout io.Writer) error {
	flags := newFlags("serve")
	port := flags.Int("port", transport.DefaultPort, "")
	socketPath := flags.String("socket", "", "")
	if err := flags.Parse(arguments); err != nil {
		return err
	}
	listener, callerOf, address, err := listen(*port, *socketPath)
	if err != nil {
		return fmt.Errorf("brood could not serve on %s: %w", address, err)
	}
	ctx, stop := untilInterrupted()
	defer stop()
	fmt.Fprintf(stdout, "brood is listening on %s\n", address)
	return api.Serve(ctx, listener, api.Server(app.New(), callerOf))
}

// listen listens on the socket when a path is given, where each caller is named by their introduction, and otherwise on the local port, where every caller is the owner.
func listen(port int, socketPath string) (net.Listener, func(net.Conn) auth.Caller, string, error) {
	if socketPath != "" {
		listener, err := transport.ListenOnSocket(socketPath)
		return listener, transport.IntroducedCaller, socketPath, err
	}
	listener, err := transport.ListenOnPort(port)
	return listener, transport.OwnerOfEveryConnection, "http://" + transport.PortAddress(port), err
}

// status prints the running brood's version and who brood sees as the caller.
func status(arguments []string, stdout io.Writer) error {
	flags := newFlags("status")
	port := flags.Int("port", transport.DefaultPort, "")
	if err := flags.Parse(arguments); err != nil {
		return err
	}
	client := http.Client{Timeout: statusTimeout}
	response, err := client.Get("http://" + transport.PortAddress(*port) + "/api/status")
	if errors.Is(err, syscall.ECONNREFUSED) {
		return fmt.Errorf("brood is not running on port %d: start it with `brood serve`", *port)
	}
	if err != nil {
		return fmt.Errorf("brood on port %d failed to answer: %w", *port, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("brood on port %d answered %s", *port, response.Status)
	}
	var answer app.Status
	if err := json.NewDecoder(response.Body).Decode(&answer); err != nil {
		return fmt.Errorf("brood on port %d answered in a form status cannot read: %w", *port, err)
	}
	owner := ""
	if answer.CallerIsOwner {
		owner = " (owner)"
	}
	fmt.Fprintf(stdout, "%s as %s%s\n", answer.Version, answer.Caller, owner)
	return nil
}

// bridge connects stdin and stdout to brood's socket as the caller --as names.
func bridge(arguments []string, stdout io.Writer) error {
	flags := newFlags("bridge")
	name := flags.String("as", "", "")
	socketPath := flags.String("socket", "", "")
	if err := flags.Parse(arguments); err != nil {
		return err
	}
	if *socketPath == "" {
		return errors.New("bridge needs --socket <path>")
	}
	caller, err := auth.Named(*name)
	if err != nil {
		return err
	}
	if err := transport.Bridge(caller, *socketPath, os.Stdin, stdout); err != nil {
		return fmt.Errorf("brood could not bridge to %s: %w", *socketPath, err)
	}
	return nil
}

// Run runs the command the arguments name and returns the exit code.
func Run(arguments []string, stdout, stderr io.Writer) int {
	if len(arguments) == 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	commands := map[string]func([]string, io.Writer) error{
		"serve":  serve,
		"status": status,
		"bridge": bridge,
	}
	command, known := commands[arguments[0]]
	switch {
	case arguments[0] == "help" || arguments[0] == "-h" || arguments[0] == "--help":
		fmt.Fprintln(stdout, usage)
		return 0
	case !known:
		fmt.Fprintf(stderr, "error: unknown command %q\n\n%s\n", arguments[0], usage)
		return 2
	}
	if err := command(arguments[1:], stdout); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	return 0
}
