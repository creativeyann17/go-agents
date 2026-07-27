package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	agents "github.com/creativeyann17/go-agents"
	"github.com/spf13/cobra"
)

// sharedSandboxFlags holds the flags common to run and shell — each
// command owns its own instance so flag values never leak between them.
type sharedSandboxFlags struct {
	agent           string
	model           string
	configMode      string
	configName      string
	configPath      string
	memory          string
	cpus            string
	name            string
	workdir         string
	prompt          string // run only; shell leaves this empty
	image           string
	skipPermissions bool
	dockerBin       string
	extraConfig     []string
}

// addSharedSandboxFlags registers the flags common to run and shell on
// cmd, binding them into f.
func addSharedSandboxFlags(cmd *cobra.Command, f *sharedSandboxFlags) {
	fs := cmd.Flags()
	fs.StringVar(&f.agent, "agent", "claude", "agent: claude|grok")
	fs.StringVar(&f.model, "model", "", "model id (free-form)")
	fs.StringVar(&f.configMode, "config-mode", "local", "config mode: local|memory|custom")
	fs.StringVar(&f.configName, "config-name", "", "custom config profile name")
	fs.StringVar(&f.configPath, "config-path", "", "host path for local/custom primary config")
	fs.StringVar(&f.memory, "memory", "", "docker --memory limit")
	fs.StringVar(&f.cpus, "cpus", "", "docker --cpus limit")
	fs.StringVar(&f.name, "name", "", "container name suffix")
	fs.StringVar(&f.workdir, "workdir", "", "host work directory (default: cwd)")
	fs.StringVar(&f.image, "image", "", "docker image tag (default go-agents/<agent>:local)")
	fs.BoolVar(&f.skipPermissions, "skip-permissions", false, "pass agent skip-permissions flag when supported")
	fs.StringVar(&f.dockerBin, "docker-bin", "", "docker binary name or path (default: $DOCKER_BIN or docker)")
	fs.StringArrayVar(&f.extraConfig, "extra-config", nil, "extra host path bind-mounted under the container home by basename (repeatable) — e.g. ~/.claude.json, ~/.ssh, ~/.gitconfig")
}

// toOptions resolves f into agents.Options. interactive/command/cliArgs
// are per-caller (run vs shell) rather than flags themselves.
func (f *sharedSandboxFlags) toOptions(interactive bool, command string, cliArgs []string) (agents.Options, error) {
	agent, err := parseAgentFlag(f.agent)
	if err != nil {
		return agents.Options{}, err
	}
	mode, err := agents.ParseConfigMode(f.configMode)
	if err != nil {
		return agents.Options{}, err
	}
	workdir := strings.TrimSpace(f.workdir)
	if workdir == "" {
		wd, err := os.Getwd()
		if err != nil {
			return agents.Options{}, fmt.Errorf("workdir: %w", err)
		}
		workdir = wd
	}
	// Resolve relative workdir to absolute so docker -v always gets a full path.
	if !filepath.IsAbs(workdir) {
		abs, err := filepath.Abs(workdir)
		if err != nil {
			return agents.Options{}, fmt.Errorf("workdir: %w", err)
		}
		workdir = abs
	}

	cfg := agents.Config{
		Mode:           mode,
		Name:           strings.TrimSpace(f.configName),
		HostPath:       strings.TrimSpace(f.configPath),
		ExtraHostPaths: f.extraConfig,
	}
	if mode == agents.ConfigModeCustom && cfg.Name == "" && cfg.HostPath == "" {
		return agents.Options{}, errors.New("--config-mode custom requires --config-name or --config-path")
	}

	return agents.Options{
		Agent:           agent,
		Config:          cfg,
		WorkDir:         workdir,
		Model:           strings.TrimSpace(f.model),
		Prompt:          strings.TrimSpace(f.prompt),
		Memory:          strings.TrimSpace(f.memory),
		CPUs:            strings.TrimSpace(f.cpus),
		Name:            strings.TrimSpace(f.name),
		Image:           strings.TrimSpace(f.image),
		SkipPermissions: f.skipPermissions,
		DockerCLI:       strings.TrimSpace(f.dockerBin),
		Interactive:     interactive,
		Command:         command,
		CLIArgs:         cliArgs,
		Stdin:           os.Stdin,
		Stdout:          os.Stdout,
		Stderr:          os.Stderr,
	}, nil
}

// parseAgentFlag validates a raw --agent value against the library's enum.
func parseAgentFlag(s string) (agents.Agent, error) {
	a := agents.Agent(strings.ToLower(strings.TrimSpace(s)))
	if !a.Valid() {
		return "", fmt.Errorf("unknown agent %q (want claude|grok)", s)
	}
	return a, nil
}

// parseAgentFilter is parseAgentFlag but empty input means "no filter" —
// the shape ls/kill/config ls need for an optional --agent.
func parseAgentFilter(s string) (agents.Agent, error) {
	if strings.TrimSpace(s) == "" {
		return "", nil
	}
	return parseAgentFlag(s)
}
