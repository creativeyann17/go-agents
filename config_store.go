package agents

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// CustomConfigsDir is the directory under dataRoot that holds named
// ConfigModeCustom volumes: <dataRoot>/configs/<agent>/<name>.
func CustomConfigsDir(dataRoot string, agent Agent) string {
	return filepath.Join(dataRoot, "configs", agent.String())
}

// ListCustomConfigs returns the names of durable custom config profiles
// for agent under dataRoot (default DefaultDataRoot when empty). Missing
// directory yields an empty list, not an error.
func ListCustomConfigs(agent Agent, dataRoot string) ([]string, error) {
	if !agent.Valid() {
		return nil, fmt.Errorf("agents: invalid agent %q", agent)
	}
	root, err := resolveDataRoot(dataRoot)
	if err != nil {
		return nil, err
	}
	dir := CustomConfigsDir(root, agent)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("agents: list custom configs: %w", err)
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	return names, nil
}

// RemoveCustomConfig deletes the named custom config directory for
// agent. name must be a single path segment (same rules as Config.Name).
// Returns an error if the profile does not exist.
func RemoveCustomConfig(agent Agent, name, dataRoot string) error {
	if !agent.Valid() {
		return fmt.Errorf("agents: invalid agent %q", agent)
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("agents: empty config name")
	}
	if strings.Contains(name, "/") || strings.Contains(name, string(filepath.Separator)) ||
		name == "." || name == ".." {
		return fmt.Errorf("agents: custom config Name must be a single path segment, got %q", name)
	}
	root, err := resolveDataRoot(dataRoot)
	if err != nil {
		return err
	}
	dir := filepath.Join(CustomConfigsDir(root, agent), name)
	// Resolve to absolute and ensure still under configs tree (no symlink escape).
	abs, err := filepath.Abs(dir)
	if err != nil {
		return fmt.Errorf("agents: resolve config path: %w", err)
	}
	base, err := filepath.Abs(CustomConfigsDir(root, agent))
	if err != nil {
		return fmt.Errorf("agents: resolve configs dir: %w", err)
	}
	if abs != base && !strings.HasPrefix(abs, base+string(filepath.Separator)) {
		return fmt.Errorf("agents: config path escapes data root")
	}
	fi, err := os.Stat(abs)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("agents: custom config %q for %s not found", name, agent)
		}
		return fmt.Errorf("agents: stat custom config: %w", err)
	}
	if !fi.IsDir() {
		return fmt.Errorf("agents: custom config %q is not a directory", name)
	}
	if err := os.RemoveAll(abs); err != nil {
		return fmt.Errorf("agents: remove custom config %q: %w", name, err)
	}
	return nil
}

func resolveDataRoot(dataRoot string) (string, error) {
	if strings.TrimSpace(dataRoot) != "" {
		return dataRoot, nil
	}
	return DefaultDataRoot()
}
