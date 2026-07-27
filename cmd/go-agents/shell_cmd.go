package main

import (
	"fmt"

	agents "github.com/creativeyann17/go-agents"
	"github.com/spf13/cobra"
)

var shellFlags = &sharedSandboxFlags{}

var shellCmd = &cobra.Command{
	Use:     "shell",
	Short:   "Open an interactive shell in a sandbox",
	Example: `go-agents shell --agent claude --workdir .`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Empty CLIArgs so model/prompt flags are never injected into bash.
		opts, err := shellFlags.toOptions(true, "/bin/bash", []string{})
		if err != nil {
			return err
		}
		if err := agents.DockerAvailable(opts.DockerCLI); err != nil {
			return err
		}
		fmt.Fprintf(cmd.ErrOrStderr(), "go-agents: shell in %s sandbox (config=%s)…\n", opts.Agent, opts.Config.Mode)
		return agents.RunContext(cmd.Context(), opts)
	},
}

func init() {
	addSharedSandboxFlags(shellCmd, shellFlags)
	rootCmd.AddCommand(shellCmd)
}
