package main

import (
	"embed"
	"os"

	"github.com/boykush/livt/cmd"
)

// The files themselves and no copy of them, so what livt says of its own words
// is what this repository said when it was built. Embedding reaches only below
// the package's directory, which is why they are named here and not in cmd.
//
//go:embed ubiquitous internal/glossary/en automations/boykush/livt.json
var own embed.FS

func main() {
	if err := cmd.Execute(own); err != nil {
		os.Exit(1)
	}
}
