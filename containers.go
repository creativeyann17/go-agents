package agents

import (
	"bufio"
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// ContainerNamePrefix is the shared prefix for every sandbox container
// name (sandboxed-<agent>-…). Used by ListContainers / KillContainer
// and by Agent.ContainerNamePrefix.
const SandboxNamePrefix = "sandboxed-"

// Container is one running (or recently listed) sandbox container from
// `docker ps`.
type Container struct {
	ID     string
	Name   string
	Image  string
	Status string
}

// IsSandboxName reports whether name looks like a go-agents sandbox
// container (sandboxed-…).
func IsSandboxName(name string) bool {
	return strings.HasPrefix(name, SandboxNamePrefix)
}

// ListContainers returns running containers whose names start with
// sandboxed- (optionally restricted to one agent: sandboxed-<agent>-).
// Empty agent lists every sandbox container.
// Optional dockerCLI is passed to ResolveDockerCLI (empty → DOCKER_BIN / "docker").
func ListContainers(agent Agent, dockerCLI ...string) ([]Container, error) {
	cli := ""
	if len(dockerCLI) > 0 {
		cli = dockerCLI[0]
	}
	return listContainers(ResolveDockerCLI(cli), agent)
}

func listContainers(cli string, agent Agent) ([]Container, error) {
	if err := dockerAvailable(cli); err != nil {
		return nil, err
	}
	filter := SandboxNamePrefix
	if agent != "" {
		if !agent.Valid() {
			return nil, fmt.Errorf("agents: invalid agent %q", agent)
		}
		filter = agent.ContainerNamePrefix() + "-"
	}
	// Format: id\tname\timage\tstatus — one container per line.
	cmd := exec.Command(cli, "ps",
		"--filter", "name="+filter,
		"--format", "{{.ID}}\t{{.Names}}\t{{.Image}}\t{{.Status}}",
	)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("agents: docker ps: %w", err)
	}
	return parseContainerList(out, filter)
}

// parseContainerList filters docker ps rows to names that still match
// the prefix (docker --filter name= is a substring match, so we tighten).
func parseContainerList(out []byte, namePrefix string) ([]Container, error) {
	var list []Container
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 4)
		if len(parts) < 4 {
			// tolerate missing status
			for len(parts) < 4 {
				parts = append(parts, "")
			}
		}
		name := parts[1]
		// docker may return comma-separated names; take the first.
		if i := strings.IndexByte(name, ','); i >= 0 {
			name = name[:i]
		}
		name = strings.TrimSpace(name)
		if !strings.HasPrefix(name, namePrefix) {
			continue
		}
		list = append(list, Container{
			ID:     parts[0],
			Name:   name,
			Image:  parts[2],
			Status: parts[3],
		})
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return list, nil
}

// KillContainer stops a sandbox container by name (or id). Refuses
// names that do not look like go-agents sandboxes unless force is true,
// so a typo cannot kill an unrelated container. Issues `docker kill`
// then `docker rm -f` as a safety net when --rm did not clean up.
// Optional dockerCLI is passed to ResolveDockerCLI (empty → DOCKER_BIN / "docker").
func KillContainer(name string, force bool, dockerCLI ...string) error {
	cli := ""
	if len(dockerCLI) > 0 {
		cli = dockerCLI[0]
	}
	return killContainer(ResolveDockerCLI(cli), name, force)
}

func killContainer(cli, name string, force bool) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("agents: empty container name")
	}
	if !force && !IsSandboxName(name) {
		return fmt.Errorf("agents: refuse to kill %q (not a %s* sandbox; pass force to override)", name, SandboxNamePrefix)
	}
	if err := dockerAvailable(cli); err != nil {
		return err
	}
	killErr := exec.Command(cli, "kill", name).Run()
	// rm -f always: container may already be dead; --rm may have failed.
	rmErr := exec.Command(cli, "rm", "-f", name).Run()
	if killErr != nil && rmErr != nil {
		return fmt.Errorf("agents: docker kill/rm %q: kill: %v; rm: %v", name, killErr, rmErr)
	}
	return nil
}

// ResolveContainerName expands a short suffix or full name into the
// name used with docker. If s already starts with sandboxed-, it is
// returned as-is. If agent is set and s has no prefix, returns
// sandboxed-<agent>-<s>. Otherwise returns s unchanged (caller may
// pass a full name).
func ResolveContainerName(agent Agent, s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}
	if IsSandboxName(s) {
		return s
	}
	if agent.Valid() {
		return ContainerName(agent, s)
	}
	return s
}
