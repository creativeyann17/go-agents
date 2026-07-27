package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestRootHelp(t *testing.T) {
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetErr(&out)
	rootCmd.SetArgs([]string{"--help"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if !strings.Contains(out.String(), "go-agents") {
		t.Fatalf("help missing: %s", out.String())
	}
}

func TestModelsClaudeExplainsInsteadOfGuessing(t *testing.T) {
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetErr(&out)
	rootCmd.SetArgs([]string{"models", "--agent", "claude"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	got := out.String()
	if !strings.Contains(got, "no model-listing command") {
		t.Fatalf("expected the claude explanation, got: %s", got)
	}
	// The whole point: no fake/hardcoded model catalog printed as if it
	// were real data.
	if strings.Contains(got, "claude-sonnet") || strings.Contains(got, "claude-opus") {
		t.Fatalf("must not print a fabricated model list: %s", got)
	}
}

func TestRootUnknownCommand(t *testing.T) {
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetErr(&out)
	rootCmd.SetArgs([]string{"nope"})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected an error for an unknown command")
	}
	if !strings.Contains(err.Error(), "unknown command") {
		t.Fatalf("error: %v", err)
	}
}

func TestParseAgentFlag(t *testing.T) {
	a, err := parseAgentFlag("claude")
	if err != nil || a != "claude" {
		t.Fatalf("got %q %v", a, err)
	}
	if _, err := parseAgentFlag("codex"); err == nil {
		t.Fatal("expected error")
	}
}

func TestParseAgentFilter(t *testing.T) {
	a, err := parseAgentFilter("")
	if err != nil || a != "" {
		t.Fatalf("empty filter should mean no filter, got %q %v", a, err)
	}
	a, err = parseAgentFilter("grok")
	if err != nil || a != "grok" {
		t.Fatalf("got %q %v", a, err)
	}
	if _, err := parseAgentFilter("codex"); err == nil {
		t.Fatal("expected error")
	}
}

func TestIsDockerMissing(t *testing.T) {
	if !isDockerMissing(errors.New("agents: docker not found on PATH: exec: \"docker\": executable file not found in $PATH")) {
		t.Fatal("expected true")
	}
	if isDockerMissing(errors.New("other")) {
		t.Fatal("expected false")
	}
}

func TestSharedFlagsCustomRequiresName(t *testing.T) {
	f := &sharedSandboxFlags{agent: "claude", configMode: "custom", workdir: "/tmp"}
	_, err := f.toOptions(false, "", nil)
	if err == nil || !strings.Contains(err.Error(), "config-name") {
		t.Fatalf("want config-name error, got %v", err)
	}
}

func TestSharedFlagsImageSkipPermissionsDockerBin(t *testing.T) {
	f := &sharedSandboxFlags{
		agent:           "claude",
		configMode:      "local",
		workdir:         "/tmp",
		image:           "go-agents/claude:custom",
		skipPermissions: true,
		dockerBin:       "/usr/bin/docker",
	}
	opts, err := f.toOptions(false, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if opts.Image != "go-agents/claude:custom" {
		t.Fatalf("image: %q", opts.Image)
	}
	if !opts.SkipPermissions {
		t.Fatal("expected SkipPermissions")
	}
	if opts.DockerCLI != "/usr/bin/docker" {
		t.Fatalf("DockerCLI: %q", opts.DockerCLI)
	}
}

func TestAddSharedSandboxFlagsDefaultsToClaudeLocal(t *testing.T) {
	// Exercise the real pflag default-value path (not a hand-built
	// struct literal) — addSharedSandboxFlags is what actually sets
	// "claude"/"local" as defaults at registration time.
	cmd := &cobra.Command{Use: "test"}
	f := &sharedSandboxFlags{}
	addSharedSandboxFlags(cmd, f)
	f.workdir = "/tmp" // avoid touching the real cwd in a unit test

	opts, err := f.toOptions(true, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if opts.Agent != "claude" {
		t.Fatalf("agent: %q, want claude (flag default)", opts.Agent)
	}
	if opts.Config.Mode != "local" {
		t.Fatalf("config mode: %q, want local (flag default)", opts.Config.Mode)
	}
}
