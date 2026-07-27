package main

import (
	"errors"
	"fmt"
	"strings"

	agents "github.com/creativeyann17/go-agents"
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage custom config profiles",
}

var configLsAgent string

var configLsCmd = &cobra.Command{
	Use:   "ls",
	Short: "List custom config profiles",
	RunE: func(cmd *cobra.Command, args []string) error {
		var list []agents.Agent
		if s := strings.TrimSpace(configLsAgent); s != "" {
			a, err := parseAgentFlag(s)
			if err != nil {
				return err
			}
			list = []agents.Agent{a}
		} else {
			list = append([]agents.Agent{}, agents.AllAgents...)
		}

		out := cmd.OutOrStdout()
		any := false
		for _, a := range list {
			names, err := agents.ListCustomConfigs(a, "")
			if err != nil {
				return err
			}
			for _, n := range names {
				fmt.Fprintf(out, "%s\t%s\n", a, n)
				any = true
			}
		}
		if !any {
			fmt.Fprintln(out, "(no custom config profiles)")
		}
		return nil
	},
}

var (
	configRmAgent string
	configRmName  string
)

var configRmCmd = &cobra.Command{
	Use:     "rm [name]",
	Short:   "Remove a custom config profile",
	Args:    cobra.MaximumNArgs(1),
	Example: "go-agents config rm --agent claude --config-name my-profile",
	RunE: func(cmd *cobra.Command, args []string) error {
		if strings.TrimSpace(configRmAgent) == "" {
			return errors.New("config rm requires --agent")
		}
		a, err := parseAgentFlag(configRmAgent)
		if err != nil {
			return err
		}
		n := strings.TrimSpace(configRmName)
		if n == "" && len(args) > 0 {
			n = args[0]
		}
		if n == "" {
			return errors.New("config rm requires --config-name or a positional name")
		}
		if err := agents.RemoveCustomConfig(a, n, ""); err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "removed custom config %s/%s\n", a, n)
		return nil
	},
}

func init() {
	configLsCmd.Flags().StringVar(&configLsAgent, "agent", "", "agent (claude|grok); empty = list all agents")
	configRmCmd.Flags().StringVar(&configRmAgent, "agent", "", "agent (required)")
	configRmCmd.Flags().StringVar(&configRmName, "config-name", "", "profile name (required unless given positionally)")
	configCmd.AddCommand(configLsCmd, configRmCmd)
	rootCmd.AddCommand(configCmd)
}
