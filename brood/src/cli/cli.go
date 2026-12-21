package cli

import (
	"fmt"
	"io"
	"strings"
)

const usage = `Usage: brood [--headless] [options]

By default brood serves its api and web interface on available ports. --headless serves only the api.

Options:
  --port <port>     listen for the api on 127.0.0.1:<port> (default: an available port)
  --ssh <address>   also listen for SSH at <address>, such as :2222, for the users in the users file
  --origins <list>  let pages on these origins reach brood, comma separated
  --help            print this

brood keeps its users file, SSH host key and config in its data folder: ~/Library/Application Support/brood on macOS, ~/.config/brood on Linux. Use --port 4100 for a fixed api port.

Let a user in by linking their public key, such as the line in ~/.ssh/id_ed25519.pub, to their name:
  curl http://127.0.0.1:<api-port>/api/users -d '{"name": "<name>", "key": "<public key>"}'

A user reaches brood over SSH by forwarding a local port to it:
  ssh -N -L <api-port>:brood:80 -p 2222 <host>`

// Runs the command the arguments name and returns the exit code.
func Run(arguments []string, stdout, stderr io.Writer) int {
	// run the command
	var err error
	switch {
	case len(arguments) == 0:
		err = serve(nil, false, stdout)
	case arguments[0] == "--headless":
		err = serve(arguments, false, stdout)
	case arguments[0] == "serve":
		err = serve(arguments[1:], false, stdout)
	case arguments[0] == "help", arguments[0] == "-h", arguments[0] == "--help":
		fmt.Fprintln(stdout, usage)
		return 0
	case strings.HasPrefix(arguments[0], "-"):
		err = serve(arguments, false, stdout)
	default:
		fmt.Fprintf(stderr, "error: unknown command %q\n\n%s\n", arguments[0], usage)
		return 2
	}

	// report its error
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}

	return 0
}
