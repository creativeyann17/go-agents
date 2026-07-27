package agents

import (
	"fmt"
	"path/filepath"
	"strings"
)

// ConfigMode selects how an agent's config directory (.claude / .grok —
// memory, skills, credentials, sessions, …) is supplied to a sandbox
// container: bind-mount a host path (local), keep config in-container
// only (memory), or use a named durable profile dir (custom).
type ConfigMode string

const (
	// ConfigModeLocal bind-mounts a host directory into the container at
	// Agent.ContainerConfigPath. The path is either the agent's default
	// HostConfigDir (~/.claude / ~/.grok) or a caller-supplied host path.
	// Edits persist on the host across container stop/rm.
	ConfigModeLocal ConfigMode = "local"

	// ConfigModeMemory keeps config entirely inside the container
	// lifecycle: nothing is bind-mounted from the host for the agent's
	// config dir. Data may be baked into the image (Dockerfile defaults)
	// and/or written by the agent during the run; it is lost when the
	// container is removed (--rm). Useful for hermetic one-shot tests.
	ConfigModeMemory ConfigMode = "memory"

	// ConfigModeCustom bind-mounts a durable, library-managed (or
	// caller-named) host directory — typically keyed by a custom name
	// or a UUID — so config survives container stop/rm without sharing
	// the user's primary ~/.claude or ~/.grok tree. Distinct from Local
	// in intent: Local = "use my real agent home"; Custom = "use this
	// named/isolated volume that outlives the container".
	ConfigModeCustom ConfigMode = "custom"
)

// AllConfigModes is every known ConfigMode, in stable order.
var AllConfigModes = []ConfigMode{
	ConfigModeLocal,
	ConfigModeMemory,
	ConfigModeCustom,
}

// String returns the mode id.
func (m ConfigMode) String() string { return string(m) }

// Valid reports whether m is a known ConfigMode constant.
func (m ConfigMode) Valid() bool {
	switch m {
	case ConfigModeLocal, ConfigModeMemory, ConfigModeCustom:
		return true
	default:
		return false
	}
}

// ParseConfigMode maps a free-form string onto a ConfigMode.
func ParseConfigMode(s string) (ConfigMode, error) {
	m := ConfigMode(strings.ToLower(strings.TrimSpace(s)))
	if !m.Valid() {
		return "", fmt.Errorf("agents: unknown config mode %q (want local|memory|custom)", s)
	}
	return m, nil
}

// Config describes how to resolve the agent's config directory for one
// run. Zero value is not usable — Mode must be set. Fields beyond Mode
// are mode-specific; see Resolve.
type Config struct {
	// Mode selects the volume strategy (required).
	Mode ConfigMode

	// HostPath is the host directory (or file) to bind-mount for
	// ConfigModeLocal. Empty means Agent.HostConfigDir (after home
	// expansion by the caller / future sandbox layer).
	// Also accepted for ConfigModeCustom when the caller already has an
	// absolute path and does not want the library to derive one from Name.
	HostPath string

	// Name is the durable identity for ConfigModeCustom — a human label
	// or a UUID. Resolve maps it to
	// <dataRoot>/configs/<agent>/<name> (default dataRoot:
	// ~/.local/share/go-agents). Ignored for Local and Memory.
	Name string

	// ExtraHostPaths are additional host paths bind-mounted read-write
	// under ContainerHome by basename (e.g. ~/.claude.json, ~/.ssh,
	// ~/.gitconfig). Always applied for every mode — only the primary
	// config mount is mode-gated (Memory skips it).
	ExtraHostPaths []string
}

// Resolve returns the host path that should be bind-mounted at
// agent.ContainerConfigPath, or ("", false) when Mode is Memory (no
// primary config mount). dataRoot is the library data directory used to
// place Custom volumes (typically an XDG data path); ignored for Local
// and Memory. home is used to expand a leading ~ in HostPath / defaults.
//
// This is pure path logic only — it does not create directories or talk
// to Docker. Prepare owns mkdir (custom profiles) and BuildRunArgs owns -v.
func (c Config) Resolve(agent Agent, dataRoot, home string) (hostPath string, mount bool, err error) {
	if !c.Mode.Valid() {
		return "", false, fmt.Errorf("agents: invalid config mode %q", c.Mode)
	}
	if !agent.Valid() {
		return "", false, fmt.Errorf("agents: invalid agent %q", agent)
	}
	switch c.Mode {
	case ConfigModeMemory:
		return "", false, nil
	case ConfigModeLocal:
		p := strings.TrimSpace(c.HostPath)
		if p == "" {
			p = agent.HostConfigDir()
		}
		return expandHome(p, home), true, nil
	case ConfigModeCustom:
		if p := strings.TrimSpace(c.HostPath); p != "" {
			return expandHome(p, home), true, nil
		}
		name := strings.TrimSpace(c.Name)
		if name == "" {
			return "", false, fmt.Errorf("agents: custom config mode requires Name or HostPath")
		}
		if dataRoot == "" {
			return "", false, fmt.Errorf("agents: custom config mode requires dataRoot")
		}
		// Sanitize: Name is a single path segment (no slashes) so it
		// cannot escape the configs tree.
		if strings.Contains(name, "/") || strings.Contains(name, string(filepath.Separator)) ||
			name == "." || name == ".." {
			return "", false, fmt.Errorf("agents: custom config Name must be a single path segment, got %q", name)
		}
		return filepath.Join(dataRoot, "configs", agent.String(), name), true, nil
	default:
		return "", false, fmt.Errorf("agents: unhandled config mode %q", c.Mode)
	}
}

// expandHome turns ~/x into <home>/x. A bare ~ becomes home. Paths
// without a tilde prefix are returned unchanged. Empty home leaves the
// tilde form untouched (caller failed to supply home).
func expandHome(path, home string) string {
	if path == "~" {
		if home == "" {
			return path
		}
		return home
	}
	if strings.HasPrefix(path, "~/") {
		if home == "" {
			return path
		}
		return filepath.Join(home, path[2:])
	}
	return path
}
