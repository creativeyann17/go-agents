package main

import (
	"fmt"
	"strings"

	agents "github.com/creativeyann17/go-agents"
	"github.com/spf13/cobra"
)

var runFlags = &sharedSandboxFlags{}

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Run the agent CLI in a sandbox (interactive TTY unless -p)",
	Example: strings.TrimSpace(`
go-agents run --agent claude --config-mode local --workdir .
go-agents run --agent grok --config-mode memory --memory 2g --cpus 2 -p "say hi"
go-agents run --agent claude --config-mode custom --config-name my-profile -p "…"
go-agents run --agent claude --skip-permissions --image go-agents/claude:local -p "…"`),
	RunE: func(cmd *cobra.Command, args []string) error {
		// Interactive TTY when no prompt: agent drives the session.
		interactive := strings.TrimSpace(runFlags.prompt) == ""
		opts, err := runFlags.toOptions(interactive, "", nil)
		if err != nil {
			return err
		}
		if err := agents.DockerAvailable(opts.DockerCLI); err != nil {
			return err
		}
		fmt.Fprintf(cmd.ErrOrStderr(), "go-agents: starting %s (config=%s interactive=%v)…\n",
			opts.Agent, opts.Config.Mode, opts.Interactive)
		return agents.RunContext(cmd.Context(), opts)
	},
}

func init() {
	addSharedSandboxFlags(runCmd, runFlags)
	runCmd.Flags().StringVarP(&runFlags.prompt, "prompt", "p", "", "agent prompt; non-interactive when set")
	rootCmd.AddCommand(runCmd)
}
