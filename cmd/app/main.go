package main

import (
	"errors"
	"log"
	"os"

	"github.com/doomclouds/luming-replay/internal/infrastructure/handoff"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	if len(args) == 2 && args[0] == "--mcp" {
		return handoff.Serve(args[1], os.Stdin, os.Stdout)
	}
	if len(args) != 0 {
		return errors.New("usage: luming-replay [--mcp <absolute bundle folder>]")
	}
	return launch()
}
