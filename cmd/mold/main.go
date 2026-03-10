package main

import (
	"os"

	"github.com/jtieri/mold/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		os.Exit(1)
	}
}
