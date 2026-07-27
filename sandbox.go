package agents

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// WorkspaceMount is the in-container path where the host work directory
// is bind-mounted. Agents run with this as their working directory.
const WorkspaceMount = "/workspace"

// Options configures one sandboxed agent run (Start / Run / Prepare).
// Zero value is not usable — Agent, WorkDir, and a valid Config.Mode
// are required. Model is a free-form provider model id (never an enum).
type Options struct {
	// Agent selects the CLI image/binary/config conventions (required).
	Agent Agent

	// Config selects how the agent's config dir is supplied (required Mode).
	Config Config

	// WorkDir is the host directory bind-mounted at /workspace (required).
	WorkDir string

	// Model is a free-form model id passed as `--model <id>` when non-empty
	// and CLIArgs is nil. Empty means the CLI's own default.
	Model string

	// Prompt is passed as `-p <prompt>` when non-empty and CLIArgs is nil.
	Prompt string

	// CLIArgs, when non-nil, is the full argv after the container binary
	// (Model / Prompt / SkipPermissions are ignored). When nil, argv is
	// built from SkipPermissions + Model + Prompt.
	CLIArgs []string

	// SkipPermissions appends Agent.SkipPermissionsFlag when the agent
	// supports it and CLIArgs is nil. Grok does not get Claude's flag.
	SkipPermissions bool

	// Image overrides Agent.DefaultImage(). Empty uses the default.
	Image string

	// Name is the container name suffix (or full custom suffix). Empty
	// mints a random id. Final name is always
	// sandboxed-<agent>-<Name-or-id> (see Agent.ContainerNamePrefix).
	Name string

	// Memory is the docker `--memory` limit (e.g. "2g"). Empty = no flag.
	Memory string

	// CPUs is the docker `--cpus` limit (e.g. "2" or "1.5"). Empty = no flag.
	CPUs string

	// DataRoot is the library data directory for ConfigModeCustom when
	// Config.HostPath is empty (typically ~/.local/share/go-agents).
	// Empty → DefaultDataRoot() at Start/Prepare time.
	DataRoot string

	// Home expands leading ~ in config paths. Empty → os.UserHomeDir().
	Home string

	// UID / GID for docker `--user`. Zero means use the current process
	// ids (os.Getuid / os.Getgid). Negative values are passed through
	// as-is (tests may set explicit non-zero ids).
	UID int
	GID int

	// Interactive adds docker `-i -t` so the process gets a TTY and
	// stdin. Use for shell sessions and interactive agent runs (no -p).
	Interactive bool

	// Command overrides Agent.ContainerBinary when non-empty (e.g.
	// "/bin/bash" for shell). Empty keeps the agent CLI.
	Command string

	// Stdin / Stdout / Stderr are attached to the docker client process
	// before Start. Nil leaves the corresponding stream unset (library
	// callers that log to files set their own writers after Prepare, or
	// pass them here). CLI attaches os.Stdin/Stdout/Stderr.
	Stdin          io.Reader
	Stdout, Stderr io.Writer

	// DockerCLI is the docker binary name or absolute path. Empty uses
	// ResolveDockerCLI("") — DOCKER_BIN env, else "docker".
	DockerCLI string

	// useExplicitUser is set by withUser for tests that need uid 0.
	useExplicitUser bool
}

// withUser returns a copy of o that always passes uid:gid to docker,
// including 0:0 (unlike the zero-means-current default).
func (o Options) withUser(uid, gid int) Options {
	o.UID = uid
	o.GID = gid
	o.useExplicitUser = true
	return o
}

// RunArgs is the pure input to BuildRunArgs — no Docker, no path
// resolution. Prefer Prepare / Options for full config-mode handling.
type RunArgs struct {
	Image            string
	ContainerName    string
	UID, GID         int
	WorkDir          string
	PrimaryHost      string // empty → no primary config bind-mount (memory mode)
	PrimaryContainer string // e.g. /home/agent/.claude; ignored when PrimaryHost == ""
	ExtraHostPaths   []string
	// ContainerHome is $HOME inside the container for this run — where
	// extras mount and what -e HOME= is set to. Empty means the package
	// default ContainerHome (custom/memory keep it; local mirrors the
	// real host home so absolute paths a tool bakes into its own state,
	// e.g. Claude's plugin registry, resolve identically in and out of
	// the sandbox — see prepareRunArgs).
	ContainerHome string
	Memory        string
	CPUs          string
	Interactive   bool
	CLIBinary     string
	CLIArgs       []string
}

// BuildRunArgs is the pure argv builder behind Start/Run — unit-testable
// without a live docker daemon. Returns the arguments after `docker`
// (i.e. starting with "run"), with optional primary config mount,
// --memory, and --cpus.
//
// Mount rules:
//   - WorkDir → /workspace, -w /workspace
//   - PrimaryHost → PrimaryContainer (skipped when PrimaryHost empty)
//   - each extra → a.ContainerHome/<basename> (HOME-relative tools find them)
//   - --user uid:gid + -e HOME=a.ContainerHome so bind mounts stay writable
//
// a.ContainerHome empty falls back to the package default ContainerHome
// (a zero-value RunArgs built by hand, outside Prepare, keeps working).
func BuildRunArgs(a RunArgs) []string {
	home := a.ContainerHome
	if home == "" {
		home = ContainerHome
	}
	args := []string{"run", "--rm"}
	if a.Interactive {
		args = append(args, "-i", "-t")
	}
	args = append(args,
		"--name", a.ContainerName,
		"--user", fmt.Sprintf("%d:%d", a.UID, a.GID),
	)
	if m := strings.TrimSpace(a.Memory); m != "" {
		args = append(args, "--memory", m)
	}
	if c := strings.TrimSpace(a.CPUs); c != "" {
		args = append(args, "--cpus", c)
	}
	args = append(args,
		"-e", "HOME="+home,
		"-v", a.WorkDir+":"+WorkspaceMount,
		"-w", WorkspaceMount,
	)
	if a.PrimaryHost != "" {
		args = append(args, "-v", a.PrimaryHost+":"+a.PrimaryContainer)
	}
	for _, dir := range a.ExtraHostPaths {
		target := home + "/" + filepath.Base(dir)
		args = append(args, "-v", dir+":"+target)
	}
	args = append(args, a.Image, a.CLIBinary)
	return append(args, a.CLIArgs...)
}

// hasBasename reports whether any path in paths shares basename's
// basename — used to skip auto-mounting a companion config file the
// caller already listed explicitly (under any host path).
func hasBasename(paths []string, basename string) bool {
	for _, p := range paths {
		if filepath.Base(p) == basename {
			return true
		}
	}
	return false
}

// effectiveContainerHome resolves $HOME for one run. ConfigModeLocal
// mirrors the real host home (host, e.g. "/home/yann") so any tool
// state that bakes in absolute host paths resolves identically inside
// the sandbox; Custom and Memory keep the fixed generic ContainerHome
// baked into the image, matching their isolated/anonymous intent.
func effectiveContainerHome(mode ConfigMode, host string) string {
	if mode == ConfigModeLocal && host != "" {
		return host
	}
	return ContainerHome
}

// duplicateMountTarget reports the first pair of mounts that would
// resolve to the same in-container target under BuildRunArgs rules.
// Empty target means no collision. Primary may be absent (memory mode).
func duplicateMountTarget(primaryHost, primaryContainer string, extras []string, containerHome string) (target, a, b string) {
	seenTarget := map[string]string{}
	if primaryHost != "" {
		seenTarget[primaryContainer] = primaryHost
	}
	for _, dir := range extras {
		t := containerHome + "/" + filepath.Base(dir)
		if prior, ok := seenTarget[t]; ok {
			return t, prior, dir
		}
		seenTarget[t] = dir
	}
	return "", "", ""
}

// DefaultDataRoot returns the conventional library data directory
// (~/.local/share/go-agents) used for ConfigModeCustom volumes.
func DefaultDataRoot() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("agents: user home: %w", err)
	}
	return filepath.Join(home, ".local", "share", "go-agents"), nil
}

// ResolveDockerCLI returns the docker binary name or path.
// Order: non-empty override, then DOCKER_BIN environment variable, else "docker".
func ResolveDockerCLI(override string) string {
	if s := strings.TrimSpace(override); s != "" {
		return s
	}
	if s := strings.TrimSpace(os.Getenv("DOCKER_BIN")); s != "" {
		return s
	}
	return "docker"
}

// DockerAvailable reports whether the resolved docker binary is
// executable (LookPath). Optional dockerCLI is passed to ResolveDockerCLI
// (empty → DOCKER_BIN / "docker").
func DockerAvailable(dockerCLI ...string) error {
	cli := ""
	if len(dockerCLI) > 0 {
		cli = dockerCLI[0]
	}
	return dockerAvailable(ResolveDockerCLI(cli))
}

func dockerAvailable(cli string) error {
	_, err := exec.LookPath(cli)
	if err != nil {
		return fmt.Errorf("agents: docker not found on PATH: %w", err)
	}
	return nil
}

// ImageExists reports whether image is present in the local docker
// image cache (`docker image inspect`). Optional dockerCLI is passed to
// ResolveDockerCLI (empty → DOCKER_BIN / "docker").
func ImageExists(image string, dockerCLI ...string) error {
	cli := ""
	if len(dockerCLI) > 0 {
		cli = dockerCLI[0]
	}
	return imageExists(ResolveDockerCLI(cli), image)
}

func imageExists(cli, image string) error {
	if err := exec.Command(cli, "image", "inspect", image).Run(); err != nil {
		return fmt.Errorf("agents: docker image %q not found (build or pull it first): %w", image, err)
	}
	return nil
}

// ContainerName builds sandboxed-<agent>-<suffix>. Empty suffix is
// invalid — callers mint a random id when Options.Name is empty.
func ContainerName(agent Agent, suffix string) string {
	return agent.ContainerNamePrefix() + "-" + suffix
}

// Prepare validates opts, resolves config paths, checks mount collisions,
// and returns docker argv (after `docker`) plus the container name.
// Does not require Docker to be installed — pure enough for unit tests
// when Name, Home, DataRoot, and UID/GID are fully specified.
//
// For ConfigModeCustom with a library-managed path, Prepare creates the
// host directory so the bind-mount survives container stop/rm.
func Prepare(opts Options) (dockerArgs []string, containerName string, err error) {
	ra, name, err := prepareRunArgs(opts)
	if err != nil {
		return nil, "", err
	}
	return BuildRunArgs(ra), name, nil
}

// prepareRunArgs resolves Options into RunArgs + container name.
func prepareRunArgs(opts Options) (RunArgs, string, error) {
	if !opts.Agent.Valid() {
		return RunArgs{}, "", fmt.Errorf("agents: invalid agent %q", opts.Agent)
	}
	if !opts.Config.Mode.Valid() {
		return RunArgs{}, "", fmt.Errorf("agents: invalid config mode %q", opts.Config.Mode)
	}
	workDir := strings.TrimSpace(opts.WorkDir)
	if workDir == "" {
		return RunArgs{}, "", errors.New("agents: WorkDir is required")
	}

	home := opts.Home
	if home == "" {
		h, err := os.UserHomeDir()
		if err != nil {
			return RunArgs{}, "", fmt.Errorf("agents: user home: %w", err)
		}
		home = h
	}
	workDir = expandHome(workDir, home)

	dataRoot := opts.DataRoot
	if dataRoot == "" && opts.Config.Mode == ConfigModeCustom && strings.TrimSpace(opts.Config.HostPath) == "" {
		dr, err := DefaultDataRoot()
		if err != nil {
			return RunArgs{}, "", err
		}
		dataRoot = dr
	}
	dataRoot = expandHome(dataRoot, home)

	primaryHost, mount, err := opts.Config.Resolve(opts.Agent, dataRoot, home)
	if err != nil {
		return RunArgs{}, "", err
	}

	extras := make([]string, 0, len(opts.Config.ExtraHostPaths))
	for _, p := range opts.Config.ExtraHostPaths {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		extras = append(extras, expandHome(p, home))
	}

	// Auto-mount companion files (e.g. Claude's ~/.claude.json) that
	// sit beside the resolved primary config dir, best-effort: only for
	// Local (Custom's profile dir has no meaningful sibling; Memory has
	// no primary mount at all), only when actually present on the host,
	// and only if the caller didn't already list one under the same
	// basename (avoids a duplicate-mount-target error on top of a
	// redundant flag).
	if mount && opts.Config.Mode == ConfigModeLocal {
		for _, companion := range opts.Agent.CompanionConfigFiles() {
			if hasBasename(extras, companion) {
				continue
			}
			candidate := filepath.Join(filepath.Dir(primaryHost), companion)
			if info, statErr := os.Stat(candidate); statErr == nil && !info.IsDir() {
				extras = append(extras, candidate)
			}
		}
	}

	// Local mode mirrors the real host home instead of the fixed image
	// convention: Claude's plugin registry (installed_plugins.json) and
	// presumably other tools bake ABSOLUTE host paths into their own
	// state — those only resolve if the sandbox's $HOME string matches
	// the host's, not a generic /home/agent. Custom/Memory keep the
	// fixed home: those modes are explicitly about an isolated/
	// anonymous identity, not "be my real self".
	containerHome := effectiveContainerHome(opts.Config.Mode, home)
	primaryContainer := filepath.Join(containerHome, opts.Agent.HostConfigDirName())
	if !mount {
		primaryHost = ""
	}

	if target, dupA, dupB := duplicateMountTarget(primaryHost, primaryContainer, extras, containerHome); target != "" {
		return RunArgs{}, "", fmt.Errorf(
			"agents: sandbox config error: %q and %q both mount to %s inside the container — remove one of them",
			dupA, dupB, target,
		)
	}

	// Library-managed Custom volumes (Name + dataRoot, no HostPath) must
	// exist on the host so docker -v succeeds and data outlives the
	// container. Explicit HostPath is caller's responsibility.
	if mount && opts.Config.Mode == ConfigModeCustom && strings.TrimSpace(opts.Config.HostPath) == "" {
		if err := os.MkdirAll(primaryHost, 0o755); err != nil {
			return RunArgs{}, "", fmt.Errorf("agents: create custom config dir %q: %w", primaryHost, err)
		}
	}

	suffix := strings.TrimSpace(opts.Name)
	if suffix == "" {
		id, err := randomID()
		if err != nil {
			return RunArgs{}, "", err
		}
		suffix = id
	}
	// Reject path separators so --name stays a single docker name token.
	if strings.ContainsAny(suffix, "/\\") {
		return RunArgs{}, "", fmt.Errorf("agents: container Name must not contain path separators, got %q", suffix)
	}
	containerName := ContainerName(opts.Agent, suffix)

	image := strings.TrimSpace(opts.Image)
	if image == "" {
		image = opts.Agent.DefaultImage()
	}

	uid, gid := opts.UID, opts.GID
	if !opts.useExplicitUser {
		if uid == 0 {
			uid = os.Getuid()
		}
		if gid == 0 {
			gid = os.Getgid()
		}
	}

	cliArgs := opts.CLIArgs
	if cliArgs == nil {
		cliArgs = buildCLIArgs(opts.Agent, opts.Model, opts.Prompt, opts.SkipPermissions)
	}

	cliBinary := opts.Agent.ContainerBinary()
	if cmd := strings.TrimSpace(opts.Command); cmd != "" {
		cliBinary = cmd
	}

	return RunArgs{
		Image:            image,
		ContainerName:    containerName,
		UID:              uid,
		GID:              gid,
		WorkDir:          workDir,
		PrimaryHost:      primaryHost,
		PrimaryContainer: primaryContainer,
		ExtraHostPaths:   extras,
		ContainerHome:    containerHome,
		Memory:           opts.Memory,
		CPUs:             opts.CPUs,
		Interactive:      opts.Interactive,
		CLIBinary:        cliBinary,
		CLIArgs:          cliArgs,
	}, containerName, nil
}

// buildCLIArgs builds agent CLI argv from model/prompt/skip, gated on
// agent flag support (e.g. Claude-only skip-permissions flag).
func buildCLIArgs(agent Agent, model, prompt string, skipPermissions bool) []string {
	var args []string
	if skipPermissions {
		if f := agent.SkipPermissionsFlag(); f != "" {
			args = append(args, f)
		}
	}
	if model != "" {
		args = append(args, "--model", model)
	}
	if prompt != "" {
		args = append(args, "-p", prompt)
	}
	return args
}

// randomID returns a UUID v4 string without external dependencies.
func randomID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("agents: random id: %w", err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
}

// Start checks docker + image (building the default tag via EnsureImage
// when missing), then starts `docker run` asynchronously.
// wait closes the process wait; containerName can be used with
// `docker kill` (killing the client alone does not stop the container).
// Stdout/stderr of docker are left on the returned Cmd for the caller
// to attach (library does not own log files).
//
// Start uses context.Background() for image ensure/build. Prefer
// StartContext when the caller needs cancellation.
func Start(opts Options) (cmd *exec.Cmd, containerName string, wait func() error, err error) {
	return StartContext(context.Background(), opts)
}

// StartContext is Start with an explicit context for image ensure/build
// and for the docker client process lifetime (CommandContext).
func StartContext(ctx context.Context, opts Options) (cmd *exec.Cmd, containerName string, wait func() error, err error) {
	cli := ResolveDockerCLI(opts.DockerCLI)
	if err := dockerAvailable(cli); err != nil {
		return nil, "", nil, err
	}
	ra, name, err := prepareRunArgs(opts)
	if err != nil {
		return nil, "", nil, err
	}
	if err := ensureRunImage(ctx, opts.Agent, ra.Image, cli); err != nil {
		return nil, "", nil, err
	}
	dockerArgs := BuildRunArgs(ra)
	cmd = exec.CommandContext(ctx, cli, dockerArgs...)
	if opts.Stdin != nil {
		cmd.Stdin = opts.Stdin
	}
	if opts.Stdout != nil {
		cmd.Stdout = opts.Stdout
	}
	if opts.Stderr != nil {
		cmd.Stderr = opts.Stderr
	}
	if startErr := cmd.Start(); startErr != nil {
		return nil, "", nil, fmt.Errorf("agents: docker start: %w", startErr)
	}
	wait = func() error {
		return cmd.Wait()
	}
	return cmd, name, wait, nil
}

// Run is Start followed by wait — blocks until the container exits.
func Run(opts Options) error {
	return RunContext(context.Background(), opts)
}

// RunContext is Run with an explicit context (image ensure + docker process).
func RunContext(ctx context.Context, opts Options) error {
	_, _, wait, err := StartContext(ctx, opts)
	if err != nil {
		return err
	}
	return wait()
}
