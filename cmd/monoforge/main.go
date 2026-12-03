// Command monoforge generates a polyglot monorepo with one slot per layer.
package main

import (
	"os"

	"github.com/rizkyalviandra/monoforge/internal/cli"
)

// version is overridden at release time via -ldflags "-X main.version=...".
var version = "dev"

func main() { os.Exit(cli.Main(version)) }
