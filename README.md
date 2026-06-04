# Bespoke

A command-line tool for managing agentic coding workflows. Bespoke provides a professional,
reproducible, and secure execution environment for AI coding agents working on software projects.

## Why Bespoke?

Most agentic coding setups run the agent locally with full access to the host machine — the same
privileges as the user, the same filesystem, the same credentials. This creates security exposure
and tight coupling between the LLM, the agent, the project, and the machine.

Bespoke treats agents like any other developer on a team. Just as a new human developer is given a
machine, a repository, documentation, and a bootstrap script to get started — an agent gets the
same. The host machine's configuration is irrelevant; Bespoke keeps the host, the execution
environment, and the project completely decoupled.

Think of it as infrastructure management (like Ansible or Chef) applied to development workflow
architecture. Bespoke is not an IDE replacement. It is the layer that gives agents a clean,
consistent, auditable place to work.

---

## Core Concepts

Bespoke is built around three decoupled primitives.

### Runtime

Defines the container topology the agent executes inside: OS packages, networking, workspace
mounts. Specified by a `Dockerfile` and optional `docker-compose.yml`. The runtime has no
knowledge of agents, models, or projects — it defines a ceiling of what is available.

*The runtime answers: what does the execution environment look like?*

### Profile

Defines how Bespoke behaves in a given context: which agent and model to use, where to find docs
and initialization scripts, what information sources the agent may consult, and which runtime to
use. Profiles can be host-managed (`$BESPOKE_HOME/profiles/`) or project-managed
(`.bespoke/profile.toml` in the repository).

*The profile answers: how does the agent work in this context?*

### Repository

The directory being worked on. Mounted into the runtime at `/workspace/src`. Bespoke makes no
assumptions about structure or version control. A repository doesn't need to know anything about
Bespoke to be a valid target.

*The repo answers: what is the agent working on?*

### How They Relate

```
bespoke run [--profile <name>] <repo-path>
             │                  │
             │                  └── repo: mounted at /workspace/src
             └── profile: agent, model, docs path, bootstrap path
                          └── runtime: container topology
```

---

## Installation

⚠️⚠️⚠️Bespoke is in **pre-alpha**. ⚠️⚠️⚠️

The only supported install path is `go install`,
which means you'll need Go 1.23+ on your machine:

```sh
go install github.com/chrisburnor/bespoke@latest
```

This drops a `bespoke` binary in `$(go env GOBIN)` (or `$(go env GOPATH)/bin`
if `GOBIN` is unset). Make sure that directory is on your `PATH`.

To confirm the install and capture build info for bug reports:

```sh
bespoke version
```

### ⚠️⚠️⚠️ Pre-alpha caveats ⚠️⚠️⚠️
Bespoke is currently open for use by brave go developers who would like to try it out while its in development.

- **No versioning.** There are no release tags. `go install …@latest` resolves
  to the tip of `main` (as a pseudo-version), and what you get today may
  behave differently from what you got yesterday.
- **No backwards-compatibility guarantee.** Between any two installs, command
  names, flags, config schema, and on-disk layout under `$BESPOKE_HOME` may
  all change without warning. Expect to re-scaffold profiles and runtimes
  after upgrading.
- **No prebuilt binaries, no homebrew, no curl-pipe-sh installer.** These
  will come later. For now the audience is potential contributors (i.e. Go developers who can build from
  source.)

When filing a bug, include the output of `bespoke version` so the commit SHA
identifies which build you were running.

---

## Quick Start

```sh
# Scaffold a runtime
bespoke runtime new my-runtime

# Scaffold a profile
bespoke profile new my-profile

# Run an agent against a repository
bespoke run --profile my-profile ~/projects/my-repo

# Open an interactive shell in the runtime
bespoke shell --profile my-profile ~/projects/my-repo
```

---

## Configuration

### Directory Structure

```
$BESPOKE_HOME/               # default: ~/.config/bespoke
  config.toml                # global defaults
  profiles/
    <profile-name>/
      profile.toml
  runtimes/
    <runtime-name>/
      Dockerfile
      docker-compose.yml     # optional
```

A project-managed profile lives inside the repository:

```
<repo-root>/
  .bespoke/
    profile.toml             # project-managed profile
  docs/                      # project context (for humans and agents)
  bootstrap.sh               # environment initialization script
```

### Profile Resolution Order

When `bespoke run` is invoked, the active profile is resolved as follows:

1. `--profile <name>` CLI flag
2. `.bespoke/profile.toml` in the repository
3. `$BESPOKE_HOME/profiles/<inferred-name>/profile.toml`
4. Global defaults from `$BESPOKE_HOME/config.toml`

### Environment Variables

| Variable | Default | Purpose |
|---|---|---|
| `$BESPOKE_HOME` | `~/.config/bespoke` | Global Bespoke configuration directory |

### Example Configuration

```toml
# $BESPOKE_HOME/config.toml — global defaults
[defaults]
agent = "claude-code"
runtime = "base"
allowed_sources = ["docs.rs", "readthedocs.org"]

[rate_limits]
pause_threshold = 0.85       # pause at 85% of rate limit

[cost]
session_token_budget = 100000
```

```toml
# .bespoke/profile.toml — project-managed profile
runtime = "rust-base"
agent = "claude-code"
model = "anthropic/claude-sonnet-4-5"  # OpenRouter format, or direct API

[bootstrap]
path = "./bootstrap.sh"

[docs]
path = "./docs"
allowed_sources = ["docs.rs"]

[cost]
session_token_budget = 50000
```

---

## Repository Bootstrap

Any repository intended for agentic development should provide a `bootstrap.sh` script that
installs project-level dependencies (language toolchains, virtual environments, OS packages,
services, etc.). The bootstrap script runs inside the runtime as a privileged user, separate from
the agent user.

This replaces the fragile convention of listing setup steps in a README and is good practice for
human developers too.

---

## Key Features

**Security and isolation** — Agents run in containers with minimum required privileges. The host
filesystem is only accessible through explicitly defined mounts. Secrets are injected via
environment variables, never baked into images or config files.

**Agent and model agnosticism** — The repository never knows which agent or model is being used.
OpenRouter is the default integration for multi-model support; direct API access to Anthropic,
OpenAI, and others is also supported for compliance requirements (non-cloud, on-premises, etc.).

**Parallelization** — Multiple agents can work on the same repository simultaneously, each on its
own branch, submitting work for human review before merging.

**Structured escalation** — Agents have configurable retry counts and token budgets per task. When
a task exceeds its budget, the agent escalates with a structured report rather than looping
indefinitely.

**Cost controls** — Per-session and per-task token budgets are configurable. Hitting a budget
triggers escalation, not silent failure.

**Rate limiting** — The agent pauses when approaching configured rate limit thresholds and informs
the user. The agent never fails a task due to an unhandled rate limit error.

**Information source control** — Agents consult a configured list of authoritative documentation
sources by default, avoiding confusion from blog posts or outdated guides. An architect mode
allows broader access for planning tasks.

**Audit trail** — Each session produces a structured log of actions, decisions, and tokens
consumed, stored per-session and associated with the profile and repository.

---

## Supported Agents

- Claude Code *(default)*
- Codex CLI
- Hermes

---

## Workspace Layout (inside the runtime)

```
/workspace/
  src/      # repository mounted here (read-write)
  work/     # agent working directory
/home/agent/
  # dotfiles loaded from the runtime definition
```

---

## Non-Goals

- General-purpose agent access (email, messaging, documents, social accounts, etc.)
- Any graphical interface — Bespoke is a purely command-line tool
- Replacing or reimplementing agents — Bespoke wraps and configures existing agents
- Prescribing repository structure beyond minimal conventions for docs and bootstrap

---

## License

[MIT](./LICENSE) © 2026 Chris Burnor
