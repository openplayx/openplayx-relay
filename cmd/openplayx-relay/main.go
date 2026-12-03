// Command openplayx-relay runs the public, standalone Relay.
package main

import (
	relay "github.com/openplayx/openplayx-relay/src"
	"os"
)

var version = "dev"

func main() { os.Exit(relay.Run(os.Args[1:], version)) }
