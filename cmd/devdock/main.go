package main

import (
	"os"

	"github.com/FreeOps-Tools/devdock/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		os.Exit(1)
	}
}
