package agents

import "testing"

func TestParseAgent(t *testing.T) {
	cases := []struct {
		in   string
		want Agent
	}{
		{"claude", AgentClaude},
		{"claude-perso", AgentClaude},
		{"claude-work", AgentClaude},
		{"grok", AgentGrok},
		{"grok-work", AgentGrok},
		{"GROK", AgentGrok},
		{"my-grok-alias", AgentGrok},
		{"anything-else", AgentClaude},
	}
	for _, c := range cases {
		if got := ParseAgent(c.in); got != c.want {
			t.Errorf("ParseAgent(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestAgentTraitsClaude(t *testing.T) {
	a := AgentClaude
	if a.Binary() != "claude" {
		t.Fatalf("Binary = %q", a.Binary())
	}
	if a.HostConfigDir() != "~/.claude" {
		t.Fatalf("HostConfigDir = %q", a.HostConfigDir())
	}
	if a.ContainerConfigPath() != "/home/agent/.claude" {
		t.Fatalf("ContainerConfigPath = %q", a.ContainerConfigPath())
	}
	if a.ContainerBinary() != "claude" {
		t.Fatalf("ContainerBinary = %q", a.ContainerBinary())
	}
	if !a.SupportsSkipPermissions() || a.SkipPermissionsFlag() != "--dangerously-skip-permissions" {
		t.Fatalf("skip-permissions traits wrong: support=%v flag=%q", a.SupportsSkipPermissions(), a.SkipPermissionsFlag())
	}
	if a.AlwaysApproveFlag() != "" {
		t.Fatalf("AlwaysApproveFlag = %q, want empty", a.AlwaysApproveFlag())
	}
	if a.ContainerNamePrefix() != "sandboxed-claude" {
		t.Fatalf("ContainerNamePrefix = %q", a.ContainerNamePrefix())
	}
	if a.DefaultImage() != "go-agents/claude:local" {
		t.Fatalf("DefaultImage = %q", a.DefaultImage())
	}
}

func TestAgentTraitsGrok(t *testing.T) {
	a := AgentGrok
	if a.Binary() != "grok" {
		t.Fatalf("Binary = %q", a.Binary())
	}
	if a.HostConfigDir() != "~/.grok" {
		t.Fatalf("HostConfigDir = %q", a.HostConfigDir())
	}
	if a.ContainerConfigPath() != "/home/agent/.grok" {
		t.Fatalf("ContainerConfigPath = %q", a.ContainerConfigPath())
	}
	wantBin := "/usr/local/bin/grok"
	if a.ContainerBinary() != wantBin {
		t.Fatalf("ContainerBinary = %q, want %q", a.ContainerBinary(), wantBin)
	}
	if a.SupportsSkipPermissions() || a.SkipPermissionsFlag() != "" {
		t.Fatalf("grok should not support skip-permissions: support=%v flag=%q", a.SupportsSkipPermissions(), a.SkipPermissionsFlag())
	}
	if a.AlwaysApproveFlag() != "--always-approve" {
		t.Fatalf("AlwaysApproveFlag = %q", a.AlwaysApproveFlag())
	}
	if a.ContainerNamePrefix() != "sandboxed-grok" {
		t.Fatalf("ContainerNamePrefix = %q", a.ContainerNamePrefix())
	}
	if a.DefaultImage() != "go-agents/grok:local" {
		t.Fatalf("DefaultImage = %q", a.DefaultImage())
	}
}

func TestAgentValid(t *testing.T) {
	if !AgentClaude.Valid() || !AgentGrok.Valid() {
		t.Fatal("known agents should be Valid")
	}
	if Agent("codex").Valid() {
		t.Fatal("unknown agent should not be Valid")
	}
}
