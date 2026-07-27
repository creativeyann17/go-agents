// Package agents is a library for running coding-agent CLIs (Claude, Grok, …)
// in Docker sandboxes. This file holds the agent enum and the per-agent
// traits (binary, config-path, CLI flags) that replace ad-hoc
// string-contains heuristics for docker CLI / skip-permissions handling.
package agents

import (
	"fmt"
	"path/filepath"
	"strings"
)

// ContainerHome is the home directory baked into sandbox images
// (`useradd --create-home agent`). Every container config path and
// $HOME override targets this directory. Images chmod it 0777 because
// runtime always uses --user <host-uid>, which never matches the baked
// agent uid (and on node:* images uid 1000 is already the node user).
const ContainerHome = "/home/agent"

// Agent identifies a supported coding-agent CLI. Values are stable string
// ids suitable for config files, container name prefixes, and logs —
// not model ids (those stay free-form strings; see Run options later).
type Agent string

const (
	// AgentClaude is Anthropic's Claude Code CLI (`claude`).
	AgentClaude Agent = "claude"
	// AgentGrok is xAI's official Grok CLI (`grok`).
	AgentGrok Agent = "grok"
)

// AllAgents is every known Agent, in stable order.
var AllAgents = []Agent{AgentClaude, AgentGrok}

// String returns the agent id.
func (a Agent) String() string { return string(a) }

// Valid reports whether a is a known Agent constant.
func (a Agent) Valid() bool {
	switch a {
	case AgentClaude, AgentGrok:
		return true
	default:
		return false
	}
}

// ParseAgent maps a free-form command name (a shell alias, PATH binary,
// or custom command like "claude-perso" / "grok-work") onto a known
// Agent. Alias-friendly rule: any name containing "grok" is Grok;
// everything else defaults to Claude.
func ParseAgent(command string) Agent {
	if strings.Contains(strings.ToLower(command), "grok") {
		return AgentGrok
	}
	return AgentClaude
}

// ParseAgentStrict is ParseAgent but rejects empty input and returns an
// error for an empty command string.
func ParseAgentStrict(command string) (Agent, error) {
	if strings.TrimSpace(command) == "" {
		return "", fmt.Errorf("agents: empty command")
	}
	return ParseAgent(command), nil
}

// Binary is the argv0 used to invoke the agent on the host (PATH name
// for Claude; for Grok the host install is typically under ~/.grok/bin
// but callers often still type "grok" via PATH or an alias).
func (a Agent) Binary() string {
	switch a {
	case AgentGrok:
		return "grok"
	default:
		return "claude"
	}
}

// HostConfigDir is the conventional host-side config/credentials
// directory for this agent (tilde form). Used as the default when
// ConfigModeLocal has no override path.
//
//	Claude → ~/.claude
//	Grok   → ~/.grok
func (a Agent) HostConfigDir() string {
	switch a {
	case AgentGrok:
		return "~/.grok"
	default:
		return "~/.claude"
	}
}

// HostConfigDirName is the basename under $HOME (no tilde), e.g.
// ".claude" / ".grok". Handy when expanding against a known home.
func (a Agent) HostConfigDirName() string {
	switch a {
	case AgentGrok:
		return ".grok"
	default:
		return ".claude"
	}
}

// ContainerConfigPath is where the agent's config dir is mounted (or
// expected) inside a sandbox container:
//
//	Claude → /home/agent/.claude
//	Grok   → /home/agent/.grok
func (a Agent) ContainerConfigPath() string {
	return filepath.Join(ContainerHome, a.HostConfigDirName())
}

// ContainerBinary is the argv0 used inside the sandbox container.
// Claude is installed into the image PATH. Grok is copied to
// /usr/local/bin/grok (outside the config mount) so Local/Custom binds
// over /home/agent/.grok never hide the binary — the official installer
// alone would leave it under ~/.grok/bin/grok, which those mounts cover.
func (a Agent) ContainerBinary() string {
	switch a {
	case AgentGrok:
		return "/usr/local/bin/grok"
	default:
		return "claude"
	}
}

// SupportsSkipPermissions reports whether this CLI understands Claude's
// --dangerously-skip-permissions flag. Grok has no equivalent of that
// exact flag (its analogous opt-in is --always-approve). Callers that
// would pass skipPermissions=true must consult this first — otherwise
// Grok gets a flag it doesn't recognize.
func (a Agent) SupportsSkipPermissions() bool {
	return a == AgentClaude
}

// SkipPermissionsFlag is Claude's unattended-permission flag, or "" when
// the agent does not support it.
func (a Agent) SkipPermissionsFlag() string {
	if a.SupportsSkipPermissions() {
		return "--dangerously-skip-permissions"
	}
	return ""
}

// AlwaysApproveFlag is Grok's unattended-approval flag, or "" when the
// agent does not use that flag name.
func (a Agent) AlwaysApproveFlag() string {
	if a == AgentGrok {
		return "--always-approve"
	}
	return ""
}

// DefaultImage is the conventional Docker image tag for this agent when
// the caller does not override it. Same as the package-level DefaultImage.
func (a Agent) DefaultImage() string {
	return DefaultImage(a)
}

// ContainerNamePrefix is the prefix used when minting container names
// of the form sandboxed-<agent>-<uuid> (or a user-supplied suffix).
func (a Agent) ContainerNamePrefix() string {
	return "sandboxed-" + a.String()
}

// CompanionConfigFiles are host-side files that live *alongside* (not
// inside) HostConfigDir but are still needed for the agent to behave
// correctly — auto-mounted best-effort by Prepare for ConfigModeLocal
// when present on the host (never required: a fresh/empty setup with
// no companion file still runs fine).
//
//	Claude → .claude.json — Claude Code keeps its primary config file as
//	         a sibling of ~/.claude, not inside it (undocumented but
//	         real). Without it mounted, the CLI still works but prints a
//	         repeating, harmless "Claude configuration file not found"
//	         warning on every run.
//	Grok   → none — fully self-contained under ~/.grok.
func (a Agent) CompanionConfigFiles() []string {
	switch a {
	case AgentClaude:
		return []string{".claude.json"}
	default:
		return nil
	}
}
