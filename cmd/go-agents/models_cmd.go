package main

import (
	"fmt"

	agents "github.com/creativeyann17/go-agents"
	"github.com/spf13/cobra"
)

var modelsFlags = &sharedSandboxFlags{}

var modelsCmd = &cobra.Command{
	Use:     "models",
	Short:   "List available models for an agent (grok only — see claude note)",
	Example: "go-agents models --agent grok\ngo-agents models --agent grok --config-mode memory",
	RunE: func(cmd *cobra.Command, args []string) error {
		agent, err := parseAgentFlag(modelsFlags.agent)
		if err != nil {
			return err
		}
		// Claude has no model-listing command at all (checked `claude
		// --help`: --model only takes a free-form id or one of a few
		// built-in aliases like fable/opus/sonnet that the binary itself
		// knows about, not something go-agents can enumerate). Printing
		// a curated alias list here would just be hardcoding wearing a
		// different hat, and it would silently go stale the moment
		// Anthropic adds one — so this reports the limitation instead of
		// faking a list.
		if agent == agents.AgentClaude {
			fmt.Fprintln(cmd.OutOrStdout(),
				"claude has no model-listing command — pass any model id directly via --model on `run`/`shell` "+
					"(the CLI only recognizes a few built-in aliases as shortcuts, e.g. fable/opus/sonnet; "+
					"Anthropic can add or change these without go-agents knowing, so nothing is guessed or hardcoded here).")
			return nil
		}

		// grok actually exposes `grok models`, querying live state — no
		// hardcoding needed, just run it like any other CLIArgs override.
		opts, err := modelsFlags.toOptions(false, "", []string{"models"})
		if err != nil {
			return err
		}
		if err := agents.DockerAvailable(opts.DockerCLI); err != nil {
			return err
		}
		return agents.RunContext(cmd.Context(), opts)
	},
}

func init() {
	addSharedSandboxFlags(modelsCmd, modelsFlags)
	rootCmd.AddCommand(modelsCmd)
}
