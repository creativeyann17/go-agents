package main

import (
	"fmt"
	"strings"
	"text/tabwriter"

	agents "github.com/creativeyann17/go-agents"
	"github.com/spf13/cobra"
)

var (
	lsAgent     string
	lsDockerBin string
)

var lsCmd = &cobra.Command{
	Use:   "ls",
	Short: "List running sandboxed-* containers",
	RunE: func(cmd *cobra.Command, args []string) error {
		agent, err := parseAgentFilter(lsAgent)
		if err != nil {
			return err
		}
		list, err := agents.ListContainers(agent, strings.TrimSpace(lsDockerBin))
		if err != nil {
			return err
		}
		out := cmd.OutOrStdout()
		if len(list) == 0 {
			fmt.Fprintln(out, "(no running sandbox containers)")
			return nil
		}
		tw := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
		fmt.Fprintln(tw, "NAME\tIMAGE\tSTATUS\tID")
		for _, c := range list {
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", c.Name, c.Image, c.Status, c.ID)
		}
		return tw.Flush()
	},
}

func init() {
	lsCmd.Flags().StringVar(&lsAgent, "agent", "", "filter by agent (claude|grok); empty = all")
	lsCmd.Flags().StringVar(&lsDockerBin, "docker-bin", "", "docker binary name or path (default: $DOCKER_BIN or docker)")
	rootCmd.AddCommand(lsCmd)
}
