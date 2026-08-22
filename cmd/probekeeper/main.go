package main

import (
	"os"

	"github.com/limjonathan/probekeeper/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		os.Exit(1)
	}
}
