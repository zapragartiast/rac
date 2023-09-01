// Command rcp is the RaC command-line interface.
package main

import (
	"os"

	"radiant/rac/internal/cli"
)

func main() {
	os.Exit(cli.Execute(os.Args[1:], os.Stdout, os.Stderr))
}
