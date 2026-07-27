package main

import (
	"errors"
	"fmt"
	"strings"

	agents "github.com/creativeyann17/go-agents"
	"github.com/spf13/cobra"
)

var (
	killName      string
	killAgent     string
	killForce     bool
	killDockerBin string
)

var killCmd = &cobra.Command{
	Use:     "kill [name]",
	Short:   "Kill a sandbox container by name or suffix",
	Args:    cobra.MaximumNArgs(1),
	Example: "go-agents kill --name my-run --agent claude\ngo-agents kill sandboxed-claude-x",
	RunE: func(cmd *cobra.Command, args []string) error {
		n := strings.TrimSpace(killName)
		if n == "" && len(args) > 0 {
			n = args[0]
		}
		if n == "" {
			return errors.New("kill requires --name or a positional container name")
		}
		agent, err := parseAgentFilter(killAgent)
		if err != nil {
			return err
		}
		full := agents.ResolveContainerName(agent, n)
		if err := agents.KillContainer(full, killForce, strings.TrimSpace(killDockerBin)); err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "killed %s\n", full)
		return nil
	},
}

func init() {
	killCmd.Flags().StringVar(&killName, "name", "", "container name or suffix (required unless given positionally)")
	killCmd.Flags().StringVar(&killAgent, "agent", "", "agent used to expand a short --name suffix")
	killCmd.Flags().BoolVar(&killForce, "force", false, "allow killing non-sandboxed-* names")
	killCmd.Flags().StringVar(&killDockerBin, "docker-bin", "", "docker binary name or path (default: $DOCKER_BIN or docker)")
	rootCmd.AddCommand(killCmd)
}
