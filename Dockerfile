# syntax=docker/dockerfile:1
FROM golang:1.23-bookworm

# ── System dependencies ────────────────────────────────────────────────────────
# curl is needed to fetch the Node.js setup script; the rest are runtime deps.
RUN apt-get update && apt-get install -y --no-install-recommends \
        curl \
    && curl -fsSL https://deb.nodesource.com/setup_20.x | bash - \
    && apt-get install -y --no-install-recommends \
        nodejs \
        docker.io \
        git \
        gosu \
        vim \
    && rm -rf /var/lib/apt/lists/*

# ── Claude Code ────────────────────────────────────────────────────────────────
RUN npm install -g @anthropic-ai/claude-code

# ── Agent user ────────────────────────────────────────────────────────────────
# Default uid/gid match a typical dev machine. The entrypoint remaps these at
# runtime to match the host user, so files in /workspace have correct ownership.
ARG AGENT_UID=1000
ARG AGENT_GID=1000

# RUN groupadd -g ${AGENT_GID} agent \
    # && useradd -m -u ${AGENT_UID} -g ${AGENT_GID} -s /bin/bash agent

RUN if ! getent group ${AGENT_GID} > /dev/null 2>&1; then \
        groupadd -g ${AGENT_GID} agent; \
    fi \
    && useradd -m -u ${AGENT_UID} -g ${AGENT_GID} -s /bin/bash agent

# ── Agent home ────────────────────────────────────────────────────────────────
# Files placed in agent/home/ in the repository (dotfiles, config, etc.) are
# copied into the container's /home/agent. Create agent/home/.gitkeep in the
# repo if this directory does not yet exist.
COPY agent/home/ /home/agent/
RUN chown -R ${AGENT_UID}:${AGENT_GID} /home/agent
# RUN chown -R agent:agent /home/agent

# ── Workspace ─────────────────────────────────────────────────────────────────
# The repo is mounted here at runtime by docker-compose. Creating the directory
# here ensures it exists and the entrypoint can chown it before dropping privs.
RUN mkdir -p /workspace && chown ${AGENT_UID}:${AGENT_GID} /workspace
# RUN mkdir -p /workspace
# WORKDIR /workspace

# ── Entrypoint ────────────────────────────────────────────────────────────────
COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

ENTRYPOINT ["/entrypoint.sh"]
CMD ["claude", "--dangerously-skip-permissions"]
