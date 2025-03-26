// Command hoistwright works out how a building's lifts will handle its traffic and checks
// the machinery that moves them.
package main

import (
	"os"

	"github.com/craftbyte-dev/hoistwright/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
