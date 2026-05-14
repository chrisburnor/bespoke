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
    # groupmod -g "$TARGET_GID" agent
    if getent group "$TARGET_GID" > /dev/null 2>&1; then
        # Target GID already exists in the container (e.g. macOS staff = 20).
        # Just reassign the agent user's primary group rather than renumbering.
        usermod -g "$TARGET_GID" agent
    else
        groupmod -g "$TARGET_GID" agent
    fi
fi

if [ "$TARGET_UID" != "$CURRENT_UID" ]; then
    usermod -u "$TARGET_UID" agent
fi

# ── Fix ownership of mutable directories ──────────────────────────────────────
# chown -R agent:agent /home/agent /workspace
chown -R ${TARGET_UID}:${TARGET_GID} /home/agent
find /workspace -mindepth 1 -maxdepth 1 ! -name '.git' -exec chown -R ${TARGET_UID}:${TARGET_GID} {} +

# ── Drop to agent user and exec ───────────────────────────────────────────────
exec gosu agent "[ -e setup.sh ] && source setup.sh"

# CMD is set by docker compose from the profile's agent_command or shell_command.
exec su -s /bin/bash -l agent -c "cd /workspace/src && $CMD"
