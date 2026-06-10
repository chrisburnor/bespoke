#!/usr/bin/env bash
# entrypoint.sh
#
# Bind-mounted into the container at /runtime/entrypoint.sh (read-only). The
# Dockerfile points ENTRYPOINT here, so edits to this file on the host take
# effect on the next `bespoke agent ...` invocation — no rebuild required.
#
# Remaps the in-container agent user's uid/gid to match the host user so that
# files written into the mounted repo have correct ownership on the host, then
# runs $CMD as either the agent user (default) or the privileged user
# ($BESPOKE_PRIVILEGED=1) inside /workspace/src.
#
# Env vars set by Bespoke:
#   HOST_UID            numeric uid of the host user
#   HOST_GID            numeric gid of the host user
#   CMD                 shell command to exec (agent_command, shell_command, or
#                       the bootstrap script path)
#   BESPOKE_PRIVILEGED  "1" to skip the su and run $CMD directly as root

set -euo pipefail

# ── uid/gid remapping ──────────────────────────────────────────────────────────
CURRENT_GID=$(id -g agent)
CURRENT_UID=$(id -u agent)

TARGET_GID=${HOST_GID:-$CURRENT_GID}
TARGET_UID=${HOST_UID:-$CURRENT_UID}

if [ "$TARGET_GID" != "$CURRENT_GID" ]; then
    if getent group "$TARGET_GID" > /dev/null 2>&1; then
        # Target GID already exists in the container (e.g. macOS staff = 20).
        # Reassign agent's primary group rather than renumbering.
        usermod -g "$TARGET_GID" agent
    else
        groupmod -g "$TARGET_GID" agent
    fi
fi
if [ "$TARGET_UID" != "$CURRENT_UID" ]; then
    usermod -u "$TARGET_UID" agent
fi

# ── Fix ownership of mutable directories ──────────────────────────────────────
chown -R "${TARGET_UID}:${TARGET_GID}" /home/agent
find /workspace/src -mindepth 1 -maxdepth 1 ! -name '.git' \
    -exec chown -R "${TARGET_UID}:${TARGET_GID}" {} +
# /agent is bind-mounted by Bespoke when the profile sets agent_config_dir.
# Without chown the agent user can't write its session/credential state.
if [ -d /agent ]; then
    chown -R "${TARGET_UID}:${TARGET_GID}" /agent
fi

# ── Optional runtime-level env setup ──────────────────────────────────────────
# Source in this shell (still root) so env vars propagate to $CMD.
if [ -e /runtime/setup.sh ]; then
    # shellcheck disable=SC1091
    . /runtime/setup.sh
fi

# ── Run CMD ───────────────────────────────────────────────────────────────────
# Env vars to forward through `su -l` into the agent shell. `su -l` resets the
# environment by default; anything the runtime needs visible to the agent
# (credentials, model overrides, etc.) must be listed here AND declared in
# docker-compose.yml so it reaches the container in the first place.
AGENT_ENV=ANTHROPIC_API_KEY,ANTHROPIC_MODEL

# When the profile declares an agent_config_env (e.g. CLAUDE_CONFIG_DIR),
# export it pointing at the /agent bind mount and forward it through `su`.
if [ -n "${BESPOKE_AGENT_CONFIG_ENV:-}" ]; then
    export "${BESPOKE_AGENT_CONFIG_ENV}=/agent"
    AGENT_ENV="${AGENT_ENV},${BESPOKE_AGENT_CONFIG_ENV}"
fi

if [ "${BESPOKE_PRIVILEGED:-0}" = "1" ]; then
    exec bash -lc "cd /workspace/src && ${CMD}"
fi
exec su --whitelist-environment="${AGENT_ENV}" -s /bin/bash -l agent -c "cd /workspace/src && ${CMD}"
