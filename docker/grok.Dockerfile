# go-agents sandbox image for xAI's official Grok CLI.
# Binds at runtime: work dir → /workspace; optional config → /home/agent/.grok
# (ConfigModeLocal/Custom). ConfigModeMemory has no config mount.
#
# The official installer drops the binary under ~/.grok/bin/grok, which is
# the same path Local/Custom bind-mount over — an empty or host-only config
# tree would hide it. After install we copy the real binary to
# /usr/local/bin/grok (outside the config mount) so ContainerBinary stays
# available in every config mode.
#
# Runtime always passes --user <host-uid> and HOME=/home/agent, so the baked
# agent uid never matches an arbitrary host uid. /home/agent (and the baked
# .grok tree) must stay world-writable for ConfigModeMemory sessions.
#
# Build: go-agents BuildImage / `docker build -t go-agents/grok:local -f docker/grok.Dockerfile docker/`
FROM debian:12-slim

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

RUN useradd --create-home --shell /bin/bash agent

# Official install → ~/.grok/bin/grok (+ downloads tree under HOME).
USER agent
ENV HOME=/home/agent
RUN curl -fsSL https://x.ai/cli/install.sh | bash \
	&& test -x /home/agent/.grok/bin/grok

# Copy binary outside the config mount path, then world-write HOME so
# host-uid processes can write sessions under ConfigModeMemory.
USER root
RUN cp -L /home/agent/.grok/bin/grok /usr/local/bin/grok \
	&& chmod 755 /usr/local/bin/grok \
	&& test -x /usr/local/bin/grok \
	&& chmod -R 0777 /home/agent

USER agent
WORKDIR /workspace
