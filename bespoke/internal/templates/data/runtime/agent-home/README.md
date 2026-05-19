# Agent Home

This directory is bind-mounted into the container at `/home/agent/` (read-
write), so anything placed here becomes the in-container `agent` user's home.
State written by the agent (Claude Code onboarding, auth, shell history) also
persists back here across runs.

Typical contents:

- `.zshrc`, `.bashrc`, `.bash_profile` — shell configuration
- `.vimrc`, `.editorconfig` — editor configuration
- `.gitconfig` — git identity and aliases
- `.claude/`, `.codex/` — agent-specific configuration

This README is included only to demonstrate that `agent-home/` is wired
through to the runtime correctly. You can delete it once you have real
dotfiles to put here.
