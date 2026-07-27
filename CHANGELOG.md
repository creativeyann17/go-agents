# Changelog

## Unreleased

- Initial extraction of the Docker-sandboxed agent-CLI runner from
  golemforge into a standalone library: `Agent` enum + per-CLI traits
  (`agent.go`), three config volume modes — local/memory/custom
  (`config.go`), pure argv building + run/kill/list (`sandbox.go`,
  `containers.go`), Docker image build/ensure with embedded Dockerfiles
  (`image.go`, `docker/*.Dockerfile`), custom profile storage
  (`config_store.go`).
- CLI (`cmd/go-agents`) built on [Cobra](https://github.com/spf13/cobra)
  — `run`, `shell`, `models`, `images build`, `ls`, `kill`,
  `config ls|rm` — one file per subcommand, matching the
  go-docstore/go-delta/go-zip convention.
- `Agent.CompanionConfigFiles` — auto-mounts a companion file that
  lives beside (not inside) an agent's config dir when present on the
  host, e.g. Claude's `~/.claude.json`. Best-effort, `local` mode only.
- Local mode mirrors the container's `$HOME` to the real host home
  path instead of a fixed generic one, so any tool state that bakes in
  absolute host paths (e.g. Claude's plugin/skill registry) resolves
  correctly inside the sandbox. `custom`/`memory` modes keep the fixed
  generic home (isolated/anonymous identity is the point there).
- `go-agents models --agent grok` queries the CLI's own live `models`
  output — nothing hardcoded. `--agent claude` explains why there's
  nothing to list instead of guessing (no such command exists in the
  claude CLI).
