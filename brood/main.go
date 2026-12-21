package main

import (
	"os"

	"github.com/SwampPear/brood/brood/src/cli"
)

// Runs the brood command line and exits with its code.
func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
