#!/usr/bin/env bash
# entrypoint.sh
#
# Remaps the in-container agent user's uid/gid to match the host user so that
# files written into the mounted /workspace have correct ownership on the host.
# Then drops privileges and execs the supplied command as the agent user.
#
# Required env vars (passed by docker-compose / Taskfile):
#   HOST_UID  — numeric uid of the host user
#   HOST_GID  — numeric gid of the host user
#
# Optional env vars forwarded to Claude Code:
#   ANTHROPIC_API_KEY

set -euo pipefail

# ── uid/gid remapping ──────────────────────────────────────────────────────────
CURRENT_GID=$(id -g agent)
CURRENT_UID=$(id -u agent)

TARGET_GID=${HOST_GID:-$CURRENT_GID}
TARGET_UID=${HOST_UID:-$CURRENT_UID}

if [ "$TARGET_GID" != "$CURRENT_GID" ]; then
    groupmod -g "$TARGET_GID" agent
fi

if [ "$TARGET_UID" != "$CURRENT_UID" ]; then
    usermod -u "$TARGET_UID" agent
fi

# ── Fix ownership of mutable directories ──────────────────────────────────────
chown -R agent:agent /home/agent /workspace

# ── Drop to agent user and exec ───────────────────────────────────────────────
exec gosu agent "$@"