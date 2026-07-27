package main

import (
	"fmt"
	"strings"

	agents "github.com/creativeyann17/go-agents"
	"github.com/spf13/cobra"
)

var imagesCmd = &cobra.Command{
	Use:   "images",
	Short: "Manage sandbox Docker images",
}

var (
	imagesBuildAgent     string
	imagesBuildNoCache   bool
	imagesBuildDockerBin string
)

var imagesBuildCmd = &cobra.Command{
	Use:     "build",
	Short:   "Build sandbox image(s) from embedded Dockerfiles",
	Example: "go-agents images build\ngo-agents images build --agent claude",
	RunE: func(cmd *cobra.Command, args []string) error {
		cli := strings.TrimSpace(imagesBuildDockerBin)
		if err := agents.DockerAvailable(cli); err != nil {
			return err
		}

		var list []agents.Agent
		switch strings.ToLower(strings.TrimSpace(imagesBuildAgent)) {
		case "all", "":
			list = append([]agents.Agent{}, agents.AllAgents...)
		default:
			a, err := parseAgentFlag(imagesBuildAgent)
			if err != nil {
				return err
			}
			list = []agents.Agent{a}
		}

		ctx := cmd.Context()
		out := cmd.ErrOrStderr()
		for _, a := range list {
			tag := agents.DefaultImage(a)
			fmt.Fprintf(out, "go-agents: building %s…\n", tag)
			if err := agents.BuildImage(ctx, a, agents.BuildImageOptions{
				Tag:       tag,
				NoCache:   imagesBuildNoCache,
				DockerCLI: cli,
			}); err != nil {
				return err
			}
			fmt.Fprintf(out, "go-agents: built %s\n", tag)
		}
		return nil
	},
}

func init() {
	imagesBuildCmd.Flags().StringVar(&imagesBuildAgent, "agent", "all", "claude|grok|all")
	imagesBuildCmd.Flags().BoolVar(&imagesBuildNoCache, "no-cache", false, "pass --no-cache to docker build")
	imagesBuildCmd.Flags().StringVar(&imagesBuildDockerBin, "docker-bin", "", "docker binary name or path (default: $DOCKER_BIN or docker)")
	imagesCmd.AddCommand(imagesBuildCmd)
	rootCmd.AddCommand(imagesCmd)
}
