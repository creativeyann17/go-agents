# go-agents — Design

Library to run coding-agent CLIs (**Claude**, **Grok**, …) inside Docker
sandboxes. Shared implementation for applications and a terminal CLI.

Status: **complete** — library + CLI shipped. Config modes, resource
limits, and the docker-missing path were **live-verified** against a real
Docker daemon for **both Claude and Grok** (see README “Config modes”).

Module: `github.com/creativeyann17/go-agents`  
Package: `agents`

---

## Goals

- Enum / const to pick the agent (no more `strings.Contains(command, "grok")`
  as the only API).
- Three config volume modes: **local** | **memory** | **custom**.
- Model selected by **string name** (not enum) so new models work without a
  library release.
- Docker required — fail clearly when missing from `PATH`
  (`DockerAvailable` / CLI hint).
- Container names: `sandboxed-<agent>-<uuid>` (or user-supplied name).
- Configurable container **memory / CPU** (`--memory` / `--cpus` →
  `HostConfig.Memory` / `HostConfig.NanoCpus` in `docker inspect`).
- Images ship **baseline tools** an agent needs (`curl`, `git`, `ripgrep`,
  `ca-certificates`, …).
- Library + **CLI** for terminal play / smoke tests.

Non-goals for this lib: product UI, quest boards, review workflows,
worktrees, or host (non-sandbox) process launching — callers own those.

---

## Config modes (what "config" means)

Agent **config** = the CLI's home tree (`.claude` / `.grok`): credentials,
sessions, skills, memory, settings — not an application-level settings file.

| Mode | Primary config dir | Survives `docker stop`/`rm`? | Typical use |
|---|---|---|---|
| `local` | Host path (default `~/.claude` / `~/.grok`, or override) bind-mounted at container convention path | Yes (on host) | Daily-driver; host tree shared with native CLI |
| `memory` | No host bind for primary config; image defaults + in-container writes only | No | Hermetic tests, one-shots |
| `custom` | Named/UUID host dir under lib data root (or explicit `HostPath`) bind-mounted | Yes (dedicated host dir under `~/.local/share/go-agents/configs/<agent>/<name>`) | Isolated durable profiles without touching the user's main agent home |

`Config.Resolve` implements pure path logic for the three modes. Mount
creation and `docker run -v` assembly live in `Prepare` / `BuildRunArgs`
(`sandbox.go`). `Prepare` also `mkdir`s library-managed custom profile dirs,
and — `local` mode only — auto-mounts any of the agent's
`CompanionConfigFiles` found on the host (see "Agent traits" below).

**Live checks (real docker, Claude + Grok):**

1. **local** — host marker under `~/.claude` / `~/.grok` readable at the
   matching `/home/agent/<config>/<marker>` path; Grok binary still runs
   when the host tree has no `bin/` (binary is `/usr/local/bin/grok`).
2. **memory** — no primary config bind; container write never appears on
   the host; after container exit/`--rm`, a new memory run does not see it.
3. **custom** — write marker, stop/`--rm`, restart same profile name,
   marker still there (host profile dir + in-container path); empty
   custom profiles still run Grok via `/usr/local/bin/grok`.
4. **docker missing** — `PATH` without `docker` →
   `agents: docker not found on PATH: …`; CLI adds a PATH hint.
5. **limits** — `Options.Memory="256m"` / `CPUs="0.5"` → inspect shows
   `HostConfig.Memory=268435456` and `HostConfig.NanoCpus=500000000`.

`ExtraHostPaths` mount under `ContainerHome/<basename>` for **all** modes
(including memory). Only the **primary** config mount is mode-gated.

---

## Agent traits

| Trait | Claude | Grok |
|---|---|---|
| `Agent` id | `claude` | `grok` |
| Host binary (`Binary`) | `claude` | `grok` |
| Host config dir | `~/.claude` | `~/.grok` |
| Container config path | `/home/agent/.claude` | `/home/agent/.grok` |
| Container binary | `claude` (image PATH) | `/usr/local/bin/grok` (copied outside config mount so Local/Custom binds cannot hide it) |
| Skip-permissions flag | `--dangerously-skip-permissions` | *(none — use `--always-approve`)* |
| Default image tag | `go-agents/claude:local` | `go-agents/grok:local` |
| Container name prefix | `sandboxed-claude` | `sandboxed-grok` |
| Companion config files (`CompanionConfigFiles`) | `.claude.json` (sibling of `~/.claude`, undocumented but real — Claude Code's primary config file lives next to the dir, not inside it) | *(none — fully self-contained under `~/.grok`)* |

`ParseAgent(command)` alias-friendly rule: name contains `grok` → Grok,
else Claude.

Companion files are auto-mounted best-effort by `Prepare` for `ConfigModeLocal`
only, when present on the host and not already covered by a caller-supplied
`ExtraHostPaths` entry with the same basename — see "Config modes" above.

`ContainerHome` = `/home/agent` (baked into sandbox images).

---

## Public API surface

| Concern | go-agents home |
|---|---|
| Agent id + binary/config/flag traits | `Agent`, `ParseAgent` / `ParseAgentStrict`, `Binary`, `HostConfigDir`, `ContainerBinary`, `ContainerConfigPath`, `SupportsSkipPermissions`, `SkipPermissionsFlag`, `AlwaysApproveFlag` |
| Config volume strategy | `ConfigMode` (`local` \| `memory` \| `custom`), `Config`, `Config.Resolve` |
| Extra bind mounts | `Config.ExtraHostPaths` → `ContainerHome/<basename>` every mode |
| Pure docker-run argv | `BuildRunArgs` / `RunArgs` (primary mount optional for memory) |
| Mount collision check | `duplicateMountTarget` (unexported; used by `Prepare`) |
| CLI argv (model/prompt/skip) | `buildCLIArgs` inside `Prepare` (model is a **string** on `Options.Model`) |
| Docker binary | `ResolveDockerCLI`, `Options.DockerCLI`, `BuildImageOptions.DockerCLI`, `DOCKER_BIN` |
| Docker presence | `DockerAvailable` (optional dockerCLI) |
| Image presence | `ImageExists` (optional dockerCLI) |
| Image build / ensure | `DefaultImage`, `BuildImage`, `EnsureImage` (auto only for default tag) |
| Start / run | `Start` / `Run` / `StartContext` / `RunContext` / `Prepare` |
| Container naming | `ContainerName` / `Options.Name` → `sandboxed-<agent>-<id>` |
| List / kill | `ListContainers`, `KillContainer`, `IsSandboxName`, `ResolveContainerName` |
| Custom profiles on disk | `ListCustomConfigs`, `RemoveCustomConfig`, `DefaultDataRoot` |
| Embedded Dockerfiles | `docker/claude.Dockerfile`, `docker/grok.Dockerfile` |

Callers that need product CRUD, settings UI, log files, or host (non-Docker)
process launch keep those outside this module and call `Start` / `KillContainer`
as needed.

---

## Package layout

```
go-agents/
  go.mod
  LICENSE           # MIT
  DESIGN.md
  README.md
  Makefile
  agent.go          # Agent enum + traits
  config.go         # ConfigMode + Config.Resolve
  sandbox.go        # BuildRunArgs, Prepare, Start, Run, ResolveDockerCLI, DockerAvailable, ImageExists
  sandbox_test.go   # pure argv + config-mode / limits / naming / dup-mount tests
  image.go          # DefaultImage, BuildImage, EnsureImage, go:embed docker/*
  image_test.go     # tag naming + embed integrity + build argv + ResolveDockerCLI
  containers.go     # ListContainers, KillContainer, sandbox name helpers
  config_store.go   # ListCustomConfigs / RemoveCustomConfig under data root
  docker/           # claude + grok Dockerfiles (tool baseline; embedded)
  cmd/go-agents/    # CLI: run, shell, images build, ls, kill, config ls|rm
  agent_test.go / config_test.go / containers_test.go / config_store_test.go
```

---

## CLI

Built on [Cobra](https://github.com/spf13/cobra) (`cmd/go-agents/*_cmd.go`,
one file per subcommand — same convention as go-delta/go-zip/go-docstore),
not the stdlib `flag` package.

```text
go-agents run --agent claude --model claude-sonnet-5 --config-mode local --workdir . -p "…"
go-agents run --agent claude --extra-config ~/.ssh --extra-config ~/.gitconfig -p "…"
go-agents run --agent grok --config-mode memory --memory 2g --cpus 2 -p "…"
go-agents run --agent claude --config-mode custom --config-name my-profile -p "…"
go-agents run --agent claude --skip-permissions --image go-agents/claude:local -p "…"
go-agents shell --agent claude --workdir .
go-agents models --agent grok    # real `grok models` output, not hardcoded
go-agents models --agent claude  # explains why there's nothing to list — claude has no such command
go-agents images build [--agent claude|grok|all] [--no-cache] [--docker-bin PATH]
go-agents ls [--agent claude|grok] [--docker-bin PATH]
go-agents kill --name <suffix|full> [--agent claude] [--docker-bin PATH]
go-agents config ls [--agent claude]
go-agents config rm --agent claude --config-name my-profile
```

`run` without `-p` attaches an interactive TTY (`-i -t`); with `-p` it is
non-interactive. Missing docker → hard error + PATH / `--docker-bin` /
`DOCKER_BIN` hint. CLI also exposes `--image`, `--skip-permissions`,
`--extra-config` (repeatable — mirrors `Config.ExtraHostPaths`), and
`--docker-bin` (mirrors `Options.Image` / `SkipPermissions` / `DockerCLI`).

---

## Images & tools

Embedded under `docker/` (`go:embed`), built by `BuildImage` / auto-ensured
by `Start` when the **default** tag is missing:

| Agent | Base | CLI install | Default tag |
|---|---|---|---|
| Claude | `node:20-slim` | `npm i -g @anthropic-ai/claude-code` | `go-agents/claude:local` |
| Grok | `debian:12-slim` | `curl … x.ai/cli/install.sh` then `cp -L` → `/usr/local/bin/grok` | `go-agents/grok:local` |

**Mandatory tool baseline** (both images): `ca-certificates`, `curl`, `wget`,
`git`, `jq`, `ripgrep`, `less`, `unzip`, `tar`, `procps`, `python3`.

**World-writable HOME:** `Start`/`Run` always pass `--user <host-uid:gid>` and
`-e HOME=/home/agent`. The Dockerfile `useradd agent` uid never matches an
arbitrary host uid (on `node:*`, uid 1000 is already `node`). Both images
therefore `chmod 0777 /home/agent` (grok also world-writes the baked `.grok`
tree) so **ConfigModeMemory** can create sessions without a config bind.
Local/Custom still bind-mount host trees over the config path.

Grok's CLI is installed via the official script (lands under
`~/.grok/bin/grok`) then **copied to `/usr/local/bin/grok`**. That path is
outside the config bind, so **ConfigModeLocal** / **Custom** host trees
(credentials/sessions) never mask the binary — including empty custom
profiles. ConfigModeMemory needs no host config mount either.

Resource flags (`--memory`, `--cpus`) are runner options, not image concerns.

**Image tags:** default is `go-agents/<agent>:local`. `EnsureImage` only
auto-builds that default tag. Callers that persist a custom `Options.Image`
must rebuild that tag themselves (or leave empty to use `DefaultImage`).

---

## Known library nits

- Docker binary is overridable via `Options.DockerCLI` /
  `BuildImageOptions.DockerCLI`, `DOCKER_BIN`, or CLI `--docker-bin`
  (resolution: explicit override → env → `"docker"`; see `ResolveDockerCLI`).
- `KillContainer` reports success when the container is already gone:
  `docker rm -f` exits 0 for a missing name, so kill+rm can both “succeed”
  without proving a live container was stopped. Callers that need strict
  presence should `docker inspect` first.
- Sandboxed runs do **not** set `Pdeathsig` on the docker client (host
  process death does not auto-kill the container; use `KillContainer`).

---

## Design principles

- Performance and transparency over complexity; small pure helpers (path
  resolve, arg build) unit-tested without a daemon.
- Fail closed: missing Docker on PATH, missing image, mount collisions,
  invalid mode → hard errors with clear messages.
- Model ids are opaque strings forever.
- No product-domain types (quests, summons, lessons, UI models) in this
  module — agent sandboxes only.
- Privacy: no personal paths or identities in defaults, tests, or docs.

---

## Checklist

- [x] `go.mod` → `github.com/creativeyann17/go-agents`
- [x] `agent.go` → Agent const/enum + binary / config-path / flag traits
- [x] `config.go` → ConfigMode `local` | `memory` | `custom` + `Config.Resolve`
- [x] `DESIGN.md` → API surface + package layout
- [x] `sandbox.go` → `BuildRunArgs`, `Prepare`, `Start`/`Run`, limits, naming, config modes
- [x] Docker images + tool baseline (`docker/*.Dockerfile`, `image.go` embed/`BuildImage`/`EnsureImage`)
- [x] CLI (`cmd/go-agents`) + Makefile + README; lib `ListContainers`/`KillContainer`/`ListCustomConfigs`/`RemoveCustomConfig` + Interactive/Command on `Options`
- [x] Live-verify local / memory / custom + docker-missing + `--memory`/`--cpus` inspect (Claude + Grok); README/DESIGN match reality
- [x] Configurable docker binary (`ResolveDockerCLI` / `Options.DockerCLI` / `DOCKER_BIN` / `--docker-bin`); CLI `--image` + `--skip-permissions`; LICENSE + README quickstart
