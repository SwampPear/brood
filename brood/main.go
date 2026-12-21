// The brood binary: hands the command line to the cli package and exits with its code.

package main

import (
	"os"

	"github.com/SwampPear/brood/brood/src/cli"
)

// Runs the brood command line and exits with its code.
func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
