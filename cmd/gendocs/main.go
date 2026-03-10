// Command gendocs generates man pages for the mold CLI.
//
// Usage:
//
//	go run ./cmd/gendocs [output-dir]
//
// If output-dir is not specified, it defaults to "man".
package main

import (
	"fmt"
	"os"

	"github.com/jtieri/mold/internal/cli"
	"github.com/spf13/cobra/doc"
)

func main() {
	dir := "man"
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "error creating output directory: %v\n", err)
		os.Exit(1)
	}

	header := &doc.GenManHeader{
		Title:   "MOLD",
		Section: "1",
		Source:  "mold",
		Manual:  "Mold Manual",
	}

	cmd := cli.RootCmd()
	cmd.DisableAutoGenTag = true

	if err := doc.GenManTree(cmd, header, dir); err != nil {
		fmt.Fprintf(os.Stderr, "error generating man pages: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("man pages generated in %s/\n", dir)
}
