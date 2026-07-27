# go-agents sandbox image for the Claude Code CLI.
# Binds at runtime: work dir → /workspace; optional config → /home/agent/.claude
# (ConfigModeLocal/Custom). ConfigModeMemory uses image-only state (no config mount).
#
# Runtime always passes --user <host-uid> and HOME=/home/agent, so the baked
# agent uid never matches an arbitrary host uid (and on node:* uid 1000 is
# already taken by the node user). /home/agent must stay world-writable.
#
# Build: go-agents BuildImage / `docker build -t go-agents/claude:local -f docker/claude.Dockerfile docker/`
FROM node:20-slim

# Mandatory base toolset so agents can actually work in the sandbox.
RUN apt-get update && apt-get install -y --no-install-recommends \
	ca-certificates \
	curl \
	wget \
	git \
	jq \
	ripgrep \
	less \
	unzip \
	tar \
	procps \
	python3 \
	&& rm -rf /var/lib/apt/lists/*

RUN npm install -g @anthropic-ai/claude-code

# Create agent home, then world-write it so --user <host-uid> can create
# config/session files under ConfigModeMemory (no host bind for .claude).
RUN useradd --create-home --shell /bin/bash agent \
	&& chmod 0777 /home/agent

USER agent
WORKDIR /workspace
