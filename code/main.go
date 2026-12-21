package main

import (
	"os"

	"github.com/SwampPear/brood/code/interfaces/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
