# go-agents

[![CI](https://github.com/creativeyann17/go-agents/actions/workflows/test-and-release.yml/badge.svg)](https://github.com/creativeyann17/go-agents/actions/workflows/test-and-release.yml)
[![Release](https://img.shields.io/github/v/release/creativeyann17/go-agents)](https://github.com/creativeyann17/go-agents/releases)
[![Go Version](https://img.shields.io/github/go-mod/go-version/creativeyann17/go-agents)](go.mod)
[![License](https://img.shields.io/github/license/creativeyann17/go-agents)](LICENSE)

Library and CLI to run coding-agent CLIs (**Claude**, **Grok**, …) inside
Docker sandboxes. One implementation for apps and the terminal.

Module: `github.com/creativeyann17/go-agents`  
Package: `agents`

## Requirements

- Go 1.26+
- Docker CLI on `PATH`, or set `DOCKER_BIN` / pass `--docker-bin` /
  `Options.DockerCLI` (sandbox runs fail with a clear error when missing;
  `DockerAvailable` checks LookPath only — a missing daemon surfaces later
  as a normal `docker` client error)

## Install / build

```bash
make install   # go mod tidy
make build     # → bin/go-agents
make test
make dev       # go run … help
make run       # build + help
```

Or:

```bash
go install github.com/creativeyann17/go-agents/cmd/go-agents@latest
```

## CLI quick start

```bash
# Build sandbox images (first time / after Dockerfile changes)
go-agents images build
go-agents images build --agent claude
go-agents images build --agent grok --no-cache

# Interactive agent session (host cwd → /workspace, local ~/.claude or ~/.grok)
go-agents run --agent claude --workdir .

# Claude keeps a config file *next to* ~/.claude (not inside it) — Local
# mode auto-mounts it when present (Agent.CompanionConfigFiles), no flag
# needed. --extra-config is for anything else the agent might need:
go-agents run --agent claude --extra-config ~/.ssh --extra-config ~/.gitconfig -p "…"

# One-shot prompt (no TTY); optional resource limits
go-agents run --agent grok --config-mode memory --memory 2g --cpus 2 -p "say hi"

# Durable isolated profile (under ~/.local/share/go-agents/configs/<agent>/<name>)
go-agents run --agent claude --config-mode custom --config-name my-profile -p "…"

# Shell inside the sandbox (same mounts / limits / config modes)
go-agents shell --agent claude --workdir .

# List available models — grok exposes a real `grok models` command
# (queried live, nothing hardcoded); claude has no such command, so this
# prints an explanation instead of a guessed/stale list
go-agents models --agent grok
go-agents models --agent claude

# Running containers
go-agents ls
go-agents ls --agent grok
go-agents kill --name my-run --agent claude   # expands to sandboxed-claude-my-run
go-agents kill sandboxed-claude-my-run

# Custom config profiles
go-agents config ls
go-agents config ls --agent claude
go-agents config rm --agent claude --config-name my-profile
```

### Flags (`run` / `shell`)

| Flag | Meaning |
|------|---------|
| `--agent` | `claude` \| `grok` (default `claude`) |
| `--model` | Free-form model id |
| `--config-mode` | `local` \| `memory` \| `custom` (default `local`) |
| `--config-name` | Custom profile name (`custom` mode) |
| `--config-path` | Host path override for primary config |
| `--extra-config` | Extra host path bind-mounted under the container home by basename (repeatable) — e.g. `~/.claude.json`, `~/.ssh`, `~/.gitconfig` |
| `--memory` | Docker `--memory` (e.g. `2g`) — lands in `HostConfig.Memory` |
| `--cpus` | Docker `--cpus` (e.g. `2`) — lands in `HostConfig.NanoCpus` |
| `--name` | Container name suffix (default random uuid) |
| `--workdir` | Host dir mounted at `/workspace` (default `.`) |
| `--image` | Docker image tag (default `go-agents/<agent>:local`) |
| `--skip-permissions` | Pass agent skip-permissions flag when supported (Claude only) |
| `--docker-bin` | Docker binary name or path (default: `$DOCKER_BIN` or `docker`) |
| `-p` / `--prompt` | Agent prompt; when set, run is non-interactive |

Container names: `sandboxed-<agent>-<name-or-uuid>`.

`--docker-bin` is also accepted on `images build`, `ls`, and `kill`. Library
callers set `Options.DockerCLI` / `BuildImageOptions.DockerCLI`, or export
`DOCKER_BIN`. Resolution order: explicit override → `DOCKER_BIN` → `docker`.

When `docker` is not found, the CLI prints the library error and a
`hint: install Docker and ensure docker is on PATH (or pass --docker-bin / set DOCKER_BIN)`
line (exit 1).

## Config modes

| Mode | Primary config | Survives `docker stop` / `docker rm`? | Notes |
|------|----------------|----------------------------------------|--------|
| `local` | Host `~/.claude` / `~/.grok` (or `--config-path`) bind-mounted at `/home/agent/.claude` / `.grok` | Yes (on host) | Daily-driver; host tree is shared with native CLI |
| `memory` | No primary config bind; image-baked HOME only | No | Hermetic one-shots; writes under config path never touch the host and vanish with the container (`--rm`) |
| `custom` | Named dir under `~/.local/share/go-agents/configs/<agent>/<name>` (or `--config-path`) | Yes (host profile dir) | Isolated durable profiles; `Prepare` mkdir's the profile; stop/rm then restart still sees prior writes |

All three modes were live-verified against a real Docker daemon for **Claude
and Grok**:

- **local** — host marker under `~/.claude` / `~/.grok` is readable at the matching `/home/agent/...` path
- **memory** — no primary config bind; container write does not appear on the host; a new container after exit does not see the marker
- **custom** — write marker, stop/`--rm`, restart same `--config-name`, marker still present on host and inside the new container

`--memory` / `--cpus` were confirmed via `docker inspect` (`HostConfig.Memory` /
`HostConfig.NanoCpus`).

`ExtraHostPaths` (additional host paths such as `~/.ssh` or `~/.gitconfig`)
are still bind-mounted under `/home/agent/<basename>` for **every** mode,
including `memory` — only the primary config mount is mode-gated.

**Companion files** (`Agent.CompanionConfigFiles`, currently just Claude's
`~/.claude.json`, a config file that lives beside `~/.claude` rather than
inside it) are auto-mounted best-effort in `local` mode when present on the
host — no flag needed, and silently skipped if absent or if the caller
already listed one under the same basename via `--extra-config`. Not applied
in `custom`/`memory` (no meaningful sibling to find).

Images run as the **host uid/gid** with `HOME=/home/agent`. Image HOME is
world-writable (`chmod 0777`) so `memory` mode can write sessions without a
config mount (baked `useradd` uid never matches an arbitrary host uid).

## Library

```go
import agents "github.com/creativeyann17/go-agents"

err := agents.Run(agents.Options{
    Agent:   agents.AgentClaude,
    Config:  agents.Config{Mode: agents.ConfigModeLocal},
    WorkDir: "/path/to/repo",
    Model:   "claude-sonnet-5",
    Prompt:  "fix the bug",
    Memory:  "2g",
    CPUs:    "2",
})
```

Also exported: `Prepare`, `Start` / `StartContext`, `BuildRunArgs`,
`BuildImage` / `EnsureImage`, `ListContainers`, `KillContainer`,
`ListCustomConfigs`, `RemoveCustomConfig`, `DockerAvailable`, `ImageExists`,
`ResolveDockerCLI`, `DefaultDataRoot`.

`Start` / `Run` auto-build the default image tag (`go-agents/<agent>:local`)
via `EnsureImage` when it is missing. Custom image tags are **not** auto-built.

See [DESIGN.md](DESIGN.md) for package layout and design notes.

## License

MIT — see [LICENSE](LICENSE).

## Images

| Agent | Default tag | Base |
|-------|-------------|------|
| Claude | `go-agents/claude:local` | `node:20-slim` + `@anthropic-ai/claude-code` |
| Grok | `go-agents/grok:local` | `debian:12-slim` + official xAI CLI install → `/usr/local/bin/grok` |

Tool baseline in both images: `ca-certificates`, `curl`, `wget`, `git`,
`jq`, `ripgrep`, `less`, `unzip`, `tar`, `procps`, `python3`.

Grok's binary is copied to `/usr/local/bin/grok` (outside `/home/agent/.grok`)
so Local/Custom config binds never hide the CLI. Rebuild the image after
Dockerfile changes: `go-agents images build --agent grok`.

Dockerfiles live under `docker/` and are embedded (`go:embed`) so
`BuildImage` works without a source checkout.

## Known limitations

- `KillContainer` can report success for an already-absent name because
  `docker rm -f` exits 0 when the target is missing. Callers that need
  strict presence should `docker inspect` first.
- Sandboxed runs do **not** set `Pdeathsig` on the docker client (host
  process death does not auto-kill the container; use `KillContainer`).
