package main

import "github.com/andrewnageh/fast-mind/internal/cli"

// Populated by goreleaser at build time via -ldflags "-X main.version=…".
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	cli.SetVersion(version, commit, date)
	cli.Execute()
}
