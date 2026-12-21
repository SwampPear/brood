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
	"path/filepath"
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
  serve    Run brood, reachable over http at /api on 127.0.0.1 as the user logged in here
             --port <port>     listen on 127.0.0.1:<port> (default 4100)
             --ssh <address>   also listen for SSH at <address>, such as :2222, for the users in the users file
             --data <dir>      where the users file and SSH host key live (default: brood in the user config folder)
  status   Print the running brood's status
             --port <port>     the port brood listens on (default 4100)
  user     Change who may reach brood over SSH
             add <name> --key "<public key>"   link a public key, such as the line in ~/.ssh/id_ed25519.pub, to a user
             remove <name>                     remove the user and all their keys
             --data <dir>                      as for serve
  help     Print this

A user reaches brood over SSH by forwarding a local port to it:
  ssh -N -L 4100:brood:80 -p 2222 <host>`
	statusTimeout  = 5 * time.Second
	dataFolderMode = 0o700
	usersFileName  = "users"
	hostKeyName    = "ssh_host_ed25519_key"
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

// dataFolder returns the folder for the users file and host key, creating it readable only by this account.
func dataFolder(flagged string) (string, error) {
	folder := flagged
	if folder == "" {
		config, err := os.UserConfigDir()
		if err != nil {
			return "", fmt.Errorf("brood could not find a folder for its data: pass --data <dir>: %w", err)
		}
		folder = filepath.Join(config, "brood")
	}
	if err := os.MkdirAll(folder, dataFolderMode); err != nil {
		return "", err
	}
	return folder, nil
}

// served is one listener brood serves the api on, with how it names each connection's user.
type served struct {
	listener net.Listener
	userOf   func(net.Conn) auth.User
}

// serve runs brood on the local port, and over SSH with --ssh, until interrupted or one of them fails.
func serve(arguments []string, stdout io.Writer) error {
	flags := newFlags("serve")
	port := flags.Int("port", transport.DefaultPort, "")
	sshAddress := flags.String("ssh", "", "")
	data := flags.String("data", "", "")
	if err := flags.Parse(arguments); err != nil {
		return err
	}
	local, err := transport.ListenOnPort(*port)
	if err != nil {
		return fmt.Errorf("brood could not serve on %s: %w", transport.PortAddress(*port), err)
	}
	listeners := []served{{listener: local, userOf: transport.LocalUser}}
	fmt.Fprintf(stdout, "brood is listening on http://%s\n", transport.PortAddress(*port))
	if *sshAddress != "" {
		folder, err := dataFolder(*data)
		if err != nil {
			_ = local.Close()
			return err
		}
		users := auth.OpenUsers(filepath.Join(folder, usersFileName))
		remote, err := transport.ListenOnSSH(*sshAddress, filepath.Join(folder, hostKeyName), users)
		if err != nil {
			_ = local.Close()
			return fmt.Errorf("brood could not serve SSH on %s: %w", *sshAddress, err)
		}
		listeners = append(listeners, served{listener: remote, userOf: transport.SSHUser})
		fmt.Fprintf(stdout, "brood is listening for SSH on %s\n", *sshAddress)
	}
	return serveAll(app.New(), listeners)
}

// serveAll serves the api on every listener, stopping them all when one fails or brood is interrupted.
func serveAll(brood *app.App, listeners []served) error {
	ctx, stop := untilInterrupted()
	defer stop()
	results := make(chan error, len(listeners))
	for _, each := range listeners {
		go func() { results <- api.Serve(ctx, each.listener, api.Server(brood, each.userOf)) }()
	}
	var first error
	for range listeners {
		if err := <-results; err != nil && first == nil {
			first = err
			stop()
		}
	}
	return first
}

// status prints the running brood's version and who brood sees as the user.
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
	fmt.Fprintf(stdout, "%s as %s\n", answer.Version, answer.User)
	return nil
}

// user adds or removes a user in the users file.
func user(arguments []string, stdout io.Writer) error {
	if len(arguments) < 2 {
		return errors.New(`user needs "add <name> --key <public key>" or "remove <name>"`)
	}
	action, name := arguments[0], arguments[1]
	flags := newFlags("user")
	key := flags.String("key", "", "")
	data := flags.String("data", "", "")
	if err := flags.Parse(arguments[2:]); err != nil {
		return err
	}
	folder, err := dataFolder(*data)
	if err != nil {
		return err
	}
	users := auth.OpenUsers(filepath.Join(folder, usersFileName))
	switch action {
	case "add":
		if *key == "" {
			return errors.New(`user add needs --key "<public key>"`)
		}
		if err := users.Add(name, *key); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "%s can now reach brood over SSH with that key\n", name)
	case "remove":
		if err := users.Remove(name); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "%s can no longer reach brood over SSH\n", name)
	default:
		return fmt.Errorf("unknown user action %q: use add or remove", action)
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
		"user":   user,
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
