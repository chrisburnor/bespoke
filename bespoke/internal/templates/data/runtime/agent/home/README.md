# Agent Home

Anything placed in this directory (`agent/home/`) is treated as the source of
truth for the in-container `agent` user's home directory (`/home/agent/`).
Place dotfiles or other per-user configuration here.

Typical contents:

- `.zshrc`, `.bashrc`, `.bash_profile` — shell configuration
- `.vimrc`, `.editorconfig` — editor configuration
- `.gitconfig` — git identity and aliases
- `.claude/`, `.codex/` — agent-specific configuration

This README is included only to demonstrate that `agent/home/` is wired
through to the runtime correctly. You can delete it once you have real
dotfiles to put here.
