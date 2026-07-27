// Command go-agents is a terminal front-end for the agents sandbox library:
// run / shell into Docker sandboxes, build images, list/kill containers,
// and manage named custom config profiles.
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

// Overridden at build time via -ldflags (see Makefile).
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

var rootCmd = &cobra.Command{
	Use:     "go-agents",
	Short:   "Run coding-agent CLIs (Claude, Grok, ...) inside Docker sandboxes",
	Long:    "go-agents is the CLI companion to the go-agents library:\nrun agent CLIs inside Docker sandboxes with local, memory, or custom config volumes.",
	Version: version,
	// Subcommands resolve their own agents.Options; nothing to do here.
	SilenceUsage: true,
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "go-agents: %v\n", err)
		if isDockerMissing(err) {
			fmt.Fprintln(os.Stderr, "hint: install Docker and ensure `docker` is on PATH (or pass --docker-bin / set DOCKER_BIN)")
		}
		os.Exit(1)
	}
}

// isDockerMissing reports whether err looks like a missing-docker
// failure, so main can append an install hint.
func isDockerMissing(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()
	return strings.Contains(s, "docker not found") || strings.Contains(s, "executable file not found")
}
