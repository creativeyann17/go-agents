package agents

import (
	"context"
	"embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// dockerfiles holds the sandbox Dockerfiles shipped with the module so
// BuildImage / EnsureImage work without a checkout of the source tree.
//
//go:embed docker/*.Dockerfile
var dockerfiles embed.FS

// DefaultImage is the conventional local Docker tag for agent
// (go-agents/<agent>:local). Callers may override via Options.Image.
func DefaultImage(agent Agent) string {
	return "go-agents/" + agent.String() + ":local"
}

// BuildImageOptions configures BuildImage and EnsureImage.
type BuildImageOptions struct {
	// Tag is the image tag to build or ensure. Empty uses DefaultImage(agent).
	Tag string

	// DockerCLI is the docker binary name or path. Empty uses
	// ResolveDockerCLI("") — DOCKER_BIN env, else "docker".
	DockerCLI string

	// NoCache passes --no-cache to docker build.
	NoCache bool
}

// DockerfileEmbedPath is the path inside the embedded FS for agent's
// Dockerfile (docker/<agent>.Dockerfile).
func DockerfileEmbedPath(agent Agent) string {
	return "docker/" + agent.String() + ".Dockerfile"
}

// EmbeddedDockerfile returns the embedded Dockerfile contents for agent.
func EmbeddedDockerfile(agent Agent) ([]byte, error) {
	if !agent.Valid() {
		return nil, fmt.Errorf("agents: invalid agent %q", agent)
	}
	b, err := dockerfiles.ReadFile(DockerfileEmbedPath(agent))
	if err != nil {
		return nil, fmt.Errorf("agents: embedded dockerfile for %s: %w", agent, err)
	}
	return b, nil
}

// BuildImageArgs is the pure argv after the docker binary for an image
// build (unit-testable without a daemon). dockerfilePath is absolute or
// relative; contextDir is the build context directory.
func BuildImageArgs(tag, dockerfilePath, contextDir string, noCache bool) []string {
	args := []string{"build", "-t", tag, "-f", dockerfilePath}
	if noCache {
		args = append(args, "--no-cache")
	}
	args = append(args, contextDir)
	return args
}

// BuildImage builds the sandbox image for agent from the embedded
// Dockerfile and tags it (default go-agents/<agent>:local). Requires
// docker on PATH and network access for base images / CLI installers.
func BuildImage(ctx context.Context, agent Agent, opts BuildImageOptions) error {
	if !agent.Valid() {
		return fmt.Errorf("agents: invalid agent %q", agent)
	}
	cli := ResolveDockerCLI(opts.DockerCLI)
	if err := dockerAvailable(cli); err != nil {
		return err
	}

	content, err := EmbeddedDockerfile(agent)
	if err != nil {
		return err
	}

	tag := strings.TrimSpace(opts.Tag)
	if tag == "" {
		tag = DefaultImage(agent)
	}

	tmp, err := os.MkdirTemp("", "go-agents-build-*")
	if err != nil {
		return fmt.Errorf("agents: build temp dir: %w", err)
	}
	defer os.RemoveAll(tmp)

	// docker build -f expects a file name; keep the conventional suffix.
	dfPath := filepath.Join(tmp, agent.String()+".Dockerfile")
	if err := os.WriteFile(dfPath, content, 0o644); err != nil {
		return fmt.Errorf("agents: write dockerfile: %w", err)
	}

	args := BuildImageArgs(tag, dfPath, tmp, opts.NoCache)
	cmd := exec.CommandContext(ctx, cli, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("agents: docker build %q: %w", tag, err)
	}
	return nil
}

// EnsureImage makes sure the image for agent is present locally. If the
// tag already exists, it is a no-op. Otherwise it builds from the
// embedded Dockerfile (same as BuildImage).
//
// Tag defaults to DefaultImage(agent). Callers that pass a custom tag
// still build the agent Dockerfile and apply that tag — useful for
// aliases; Start only auto-ensures the default tag (see ensureRunImage).
func EnsureImage(ctx context.Context, agent Agent, opts BuildImageOptions) error {
	if !agent.Valid() {
		return fmt.Errorf("agents: invalid agent %q", agent)
	}
	tag := strings.TrimSpace(opts.Tag)
	if tag == "" {
		tag = DefaultImage(agent)
	}
	cli := ResolveDockerCLI(opts.DockerCLI)
	if err := imageExists(cli, tag); err == nil {
		return nil
	}
	return BuildImage(ctx, agent, opts)
}

// ensureRunImage is used by Start/Run: existing images pass through;
// missing default tags are built; missing custom tags fail with the
// ImageExists error (caller must supply or build them).
// dockerCLI is the resolved binary (already through ResolveDockerCLI).
func ensureRunImage(ctx context.Context, agent Agent, image, dockerCLI string) error {
	if err := imageExists(dockerCLI, image); err == nil {
		return nil
	}
	if image == DefaultImage(agent) {
		return BuildImage(ctx, agent, BuildImageOptions{Tag: image, DockerCLI: dockerCLI})
	}
	// Re-run inspect for a stable error (imageExists already wraps it).
	return imageExists(dockerCLI, image)
}
