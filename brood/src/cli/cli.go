package cli

import (
	"fmt"
	"io"
)

const usage = `Usage: brood <command> [options]

Commands:
  serve    Run brood, reachable over http at /api on 127.0.0.1 as the user logged in here
             --port <port>     listen on 127.0.0.1:<port> (default 4100)
             --ssh <address>   also listen for SSH at <address>, such as :2222, for the users in the users file
             --origins <list>  let the pages on these origins reach brood, comma separated, such as http://localhost:3000
             --site <folder>   serve the built site in <folder> at / beside the api, and let its pages reach brood
  help     Print this

brood keeps its users file, SSH host key and config in its data folder: ~/Library/Application Support/brood on macOS, ~/.config/brood on Linux.

Let a user in by linking their public key, such as the line in ~/.ssh/id_ed25519.pub, to their name:
  curl http://127.0.0.1:4100/api/users -d '{"name": "<name>", "key": "<public key>"}'

A user reaches brood over SSH by forwarding a local port to it:
  ssh -N -L 4100:brood:80 -p 2222 <host>`

// Runs the command the arguments name and returns the exit code.
func Run(arguments []string, stdout, stderr io.Writer) int {
	// no command
	if len(arguments) == 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}

	// run the command
	var err error
	command, rest := arguments[0], arguments[1:]
	switch command {
	case "serve":
		err = serve(rest, stdout)
	case "help", "-h", "--help":
		fmt.Fprintln(stdout, usage)
		return 0
	default:
		fmt.Fprintf(stderr, "error: unknown command %q\n\n%s\n", command, usage)
		return 2
	}

	// report its error
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}

	return 0
}
