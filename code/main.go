package main

import (
	"os"

	"github.com/SwampPear/brood/code/cli"
)

// main runs the brood command line and exits with its code.
func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
