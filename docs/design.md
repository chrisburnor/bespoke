# Bespoke

Bespoke is a command-line tool for managing agentic coding workflows. It provides a professional,
reproducible, and secure execution environment for AI coding agents working on software projects.

## Philosophy

Most guides and default setups for agentic coding assume a "hobbyist" setup where the agent runs
locally with all the access and privileges of the host user. Beyond the security concerns of an
agent with access to personal information, this creates tight coupling between the LLM model, the
agent, the project being worked on, and the machine it runs on.

Bespoke treats agents as any other developer on a team. Just as a new human developer is given a
machine, a repository, documentation, and a bootstrap script to get started — an agent should be
given the same. The human developer's laptop configuration is irrelevant to the project; similarly,
Bespoke keeps the host machine, the execution environment, and the project completely decoupled.

The closest analogies are tools like Ansible or Chef — infrastructure management tools — but
applied to development workflow architecture rather than production execution architecture. Bespoke
is not an IDE replacement. IDEs are complex, human-facing tools; agents don't need them. Bespoke
is the layer that gives agents a clean, consistent, auditable place to work.

### Non-Goals

- General-purpose agent access (email, messaging, documents, social accounts, etc.)
- Any GUI. Bespoke is a purely command-line system.
- Replacing or reimplementing agents. Bespoke wraps and configures existing agents.
- Prescribing how a repository is structured beyond a minimal convention for docs and bootstrap.
- Cost controls, audit trails, escalation, context management, prompt queues, and information
  source control. These are user-level concerns but are properly owned by the agent or orchestrator
  running inside the runtime, not by Bespoke. Bespoke enables them by making it easy to configure
  and shell into any agent environment; it does not implement them. (Analogously, Ansible does not
  tell Gunicorn where to write its logs.)

---

## Core Concepts

Bespoke is built around three decoupled concepts. Understanding their separation is essential to
understanding the design.

### Runtime

A runtime defines the container topology that the agent executes inside. This is the infrastructure
layer: what OS packages are available, how containers are networked, how the workspace is mounted.
A runtime is defined by a `Dockerfile`, a `docker-compose.yml`, and a set of supporting files
(entrypoint script, agent dotfiles, runtime config).

The runtime answers: *what does the execution environment look like?*

The runtime has no knowledge of agents, models, or projects. It defines a ceiling of what is
available; the bootstrap script (defined in the profile) installs within that ceiling for a
specific repository.

Runtimes can be host-managed (stored in `$BESPOKE_HOME/runtimes/<name>/`) or project-local
(stored in `.bespoke/runtime/` inside the repository). A project-local runtime has no name; its
presence is implicit.

### Profile

A profile defines how Bespoke behaves when working in a given context: which commands to use for
the agent and shell, where to find the bootstrap script, what documentation is available, and
which runtime to use.

The profile answers: *how does the agent work in this context?*

A profile references a runtime but is otherwise independent of it. Profiles can be host-managed
(stored in `$BESPOKE_HOME/profiles/<name>/profile.toml`) or project-managed (stored in the
repository itself as `.bespoke/profile.toml`).

### Repository (Repo)

The repository is simply the directory being worked on. It is mounted into the runtime at
`/workspace/src`. Bespoke makes no assumptions about the repository's structure or version control
system. A repo may use Git, another VCS, or no VCS at all.

The repo answers: *what is the agent working on?*

Repositories are completely agnostic to Bespoke. A repo is a valid Bespoke target whether or not
it has ever heard of Bespoke. The one convention Bespoke encourages (but does not require) is a
`docs/` directory for project context and a `bootstrap.sh` for environment initialization —
practices that are good hygiene for human developers too.

### How They Relate

```
bespoke agent run [--profile <name>] <repo-path>
                   │                  │
                   │                  └── repo: mounted at /workspace/src
                   └── profile: agent_command, bootstrap path, docs path
                                └── runtime: container topology
```

---

## Requirements

### Security and Isolation

- The agent must run inside a container with the minimum privileges needed to do its job.
- Two users exist inside the runtime: a privileged user (`root` by default) and an unprivileged
  agent user (`agent` by default). The bootstrap script runs as the privileged user; the agent
  runs as the agent user.
- The agent user's UID and GID default to the host user's UID and GID to avoid filesystem
  ownership conflicts with the mounted repository.
- The host filesystem is only accessible through explicitly defined mounts.
- Secrets and credentials are injected via environment variables, never baked into images or
  config files.

### Reusability

- A runtime can be shared across many repositories. Users should not need to define a new runtime
  for every project.
- A profile can be shared across similar projects and overridden per-repository.
- Project-managed profiles (`.bespoke/profile.toml` in the repo) allow repositories to be
  self-describing without requiring host-level setup.

### Repository Bootstrap

- Any repository intended for agentic development should provide a `bootstrap.sh` script that
  installs all project-level dependencies (language toolchains, virtual environments, OS packages,
  services, etc.).
- This is good practice for human developers as well and replaces the fragile convention of
  listing setup steps in a README.
- The bootstrap script path is configured in the profile and defaults to `./bootstrap.sh` relative
  to the repository root.
- Bootstrap is run explicitly via `bespoke agent bootstrap`, not automatically on `bespoke agent
  run`. Bootstrap can be time-consuming, is not always idempotent, and typically only needs to run
  once per environment setup.
- Bootstrap runs as the agent user by default. `--privileged` runs it as the privileged user for
  cases that require installing OS-level dependencies. Keeping the default unprivileged encourages
  runtimes that do not require root access for project setup.

### Parallelization

- Multiple agents should be able to work on the same repository simultaneously.
- Each agent works on its own branch and submits work for review before merging.
- VCS integration (branching, PR creation) is a profile-level optional feature, not a core
  assumption. Repositories without VCS simply have agents work in the directory directly.
- Parallelization is out of scope for the MVP.

### Oversight

- All agent-produced work on working branches must be reviewable by a human before merging.
- The system should support structured escalation: when an agent is stuck, it flags to the user
  rather than looping indefinitely. This is the responsibility of the agent configuration, not
  Bespoke itself.

### Agent and Model Agnosticism

- The repository must not know or care which agent or model is being used.
- The profile specifies the agent command; the repository sees only a developer doing work.
- The agent is configurable to any supported LLM via OpenRouter or direct API, to support
  requirements around open-weight models, local models, or models meeting specific compliance
  criteria (e.g. non-cloud, non-Chinese, American-hosted).

---

## Configuration

### Directory Structure

```
$BESPOKE_HOME/               # default: ~/.config/bespoke
  config.toml                # global defaults and named profile registry
  profiles/                  # host-managed profiles
    <profile-name>/
      profile.toml
  runtimes/                  # host-managed runtime definitions
    <runtime-name>/
      Dockerfile
      docker-compose.yml
      entrypoint.sh
      setup.sh               # optional; sourced by entrypoint for env setup (e.g. Xvfb)
      bespoke_config.toml    # runtime-level config (users, UID/GID)
      agent/
        home/
          .zshrc
          .vimrc
          .zsh_profile
```

Within a repository, a project-managed profile and optional project-local runtime live at:

```
<repo-root>/
  .bespoke/
    profile.toml             # project-managed profile
    runtime/                 # project-local runtime (optional)
      Dockerfile
      docker-compose.yml
      entrypoint.sh
      setup.sh
      bespoke_config.toml
      agent/
        home/
          .zshrc
          .vimrc
          .zsh_profile
  docs/                      # project context for all developers (human and agent)
  bootstrap.sh               # environment initialization script
```

### Environment Variables

| Variable | Default | Purpose |
|---|---|---|
| `$BESPOKE_HOME` | `~/.config/bespoke` | Global Bespoke configuration directory |

There is no `$BESPOKE_PROJECT_HOME` or `bespoke use` command. Profile resolution is
context-aware and automatic (see below).

### Profile Resolution Order

When any `bespoke agent` command is invoked, the active profile is resolved in this order:

1. `--profile-path <path>` CLI flag (explicit path; intended for CI and one-off invocations)
2. `--profile <name>` CLI flag (looked up in the `[profiles]` section of `$BESPOKE_HOME/config.toml`)
3. `.bespoke/profile.toml` in the repository directory
4. Global defaults from `$BESPOKE_HOME/config.toml`

### Runtime Resolution Order

When a profile specifies a runtime by name, Bespoke resolves it in this order:

1. `.bespoke/runtime/` in the repository directory (name is implicit; presence is sufficient)
2. `$BESPOKE_HOME/runtimes/<name>/`

### Configuration Schema

```toml
# $BESPOKE_HOME/config.toml — global defaults and named profile registry
[defaults]
runtime = "base"

[profiles]
# Maps short names to host-managed profile paths for use with --profile
my-rust-project = "rust-base"

[rate_limits]
pause_threshold = 0.85       # pause at 85% of rate limit
```

```toml
# profile.toml — profile-level configuration
runtime = "rust-base"        # references $BESPOKE_HOME/runtimes/rust-base/
                             # ignored if a project-local runtime exists at .bespoke/runtime/

[agent]
agent_command = "claude --dangerously-skip-permissions"
shell_command = "bash"

[bootstrap]
path = "./bootstrap.sh"      # relative to repo root

[docs]
path = "./docs"
allowed_sources = ["docs.rs"]
```

```toml
# bespoke_config.toml — runtime-level configuration (lives inside the runtime directory)
[users]
privileged_user = "root"
agent_user = "agent"

[host]
# Defaults to the host user's UID/GID at runtime to avoid ownership conflicts
# with the repo mounted at /workspace/src. Override here if needed.
uid = ""
gid = ""
```

### Entrypoint

The runtime's `entrypoint.sh` is the fixed entry point for all agent and shell invocations. It
sources `setup.sh` if present (for environment-level setup such as starting Xvfb), then runs the
command passed in via the `CMD` environment variable. `CMD` is set by Bespoke from
`profile.toml`'s `agent_command` or `shell_command` depending on the subcommand invoked.

```bash
#!/bin/bash
set -e

[ -e setup.sh ] && source setup.sh

# CMD is set by docker compose from the profile's agent_command or shell_command.
exec su -s /bin/bash -l agent -c "cd /workspace/src && $CMD"
```

`--privileged` invocations skip the `su` and run the command directly as the privileged user.

---

## Design

### CLI

Bespoke is a standalone CLI tool, not a Taskfile wrapper. This gives it a proper
`$BESPOKE_HOME` configuration hierarchy and context-aware profile resolution that a
project-level task runner cannot provide.

The Taskfile in a repository remains for project-level tasks (`task build`, `task test`,
`task lint`) and has no awareness of Bespoke. This keeps the repository fully agent-agnostic.

Bespoke has two operational modes:

**Setup** — creating and managing runtimes and profiles:

```
bespoke runtime new <name>         # scaffold a new host-managed runtime in $BESPOKE_HOME
bespoke runtime new --local        # scaffold a project-local runtime in .bespoke/runtime/
                                   # error if both <name> and --local are provided
bespoke profile new <name>         # scaffold a new host-managed profile in $BESPOKE_HOME
bespoke profile new --local        # scaffold a project-managed profile at .bespoke/profile.toml
                                   # error if both <name> and --local are provided
```

**Execution** — running agents, opening shells, and bootstrapping repositories:

```
bespoke agent run       [--profile <name> | --profile-path <path>] <repo-path>
bespoke agent shell     [--profile <name> | --profile-path <path>] [--privileged] <repo-path>
bespoke agent bootstrap [--profile <name> | --profile-path <path>] [--privileged] <repo-path>
```

All three execution commands accept the same profile resolution flags. `--profile` and
`--profile-path` are mutually exclusive.

#### `bespoke agent run`

Mounts the repository at `/workspace/src`, starts the runtime, and launches the agent interactive
session using `agent_command` from the profile. Drops the user into the agent's REPL.

#### `bespoke agent shell`

Mounts the repository and starts the runtime, then opens an interactive shell using
`shell_command` from the profile. Runs as the `agent` user by default. `--privileged` opens the
shell as the privileged user (useful for debugging the runtime environment).

#### `bespoke agent bootstrap`

Mounts the repository and starts the runtime, then executes the bootstrap script specified in the
profile's `[bootstrap]` path. Runs as the `agent` user by default. `--privileged` runs as the
privileged user, required for bootstrap scripts that install OS-level packages.

Bootstrap is not run automatically by `bespoke agent run`. It is an explicit, operator-initiated
step.

### Workspace Layout (inside the runtime)

```
/workspace/
  src/      # repo mounted here (read-write)
  work/     # agent working directory
/home/agent/
  # dotfiles loaded from the runtime definition (agent/home/)
```

### Supported Agents

Bespoke does not prescribe agents; the agent is defined entirely by `agent_command` in the
profile. The following are the expected common cases:

1. Claude Code (`claude --dangerously-skip-permissions`)
2. Codex CLI
3. Hermes

### Model Routing

Model selection is the responsibility of the agent and its configuration. OpenRouter is the
expected default for multi-model support. Direct API access to Anthropic, OpenAI, and other
providers is supported for users with compliance requirements around data routing.

---

## Ecosystem and Prior Art

The following tools address overlapping concerns and should be understood before adding scope:

- **Dagger Container-Use**: Solves parallel agent isolation via containerized Git worktrees. A
  strong candidate for integration at the runtime layer rather than reimplementing. Deliberately
  out of scope for the MVP.
- **Docker Sandboxes**: Docker Desktop's built-in agent sandboxing. Tied to Docker Desktop (GUI)
  and not composable as a library. Informs the security model.
- **DevContainers**: Team-standardized environments for IDEs. Solves the runtime standardization
  problem but is IDE-coupled. The `.devcontainer/` convention is a useful reference for the
  `.bespoke/` convention.
- **LangGraph / AutoGen / CrewAI**: Multi-agent orchestration frameworks. Relevant to the planning
  and parallelization requirements but operate at the model layer, not the infrastructure layer.

---

## Open Questions

1. **Code review tooling**: What command-line tools exist for reviewing, accepting, editing, and
   returning agent-produced branches for feedback? This affects the oversight workflow design.

2. **GUI application testing**: Repositories that include GUI applications need agents to be able
   to run and observe those applications. Running a headless display (e.g. Xvfb) inside the
   runtime via `setup.sh` is the proposed approach. Needs validation.

3. **OpenRouter alternatives**: Are there alternatives to OpenRouter worth supporting natively,
   particularly for users with on-premises or air-gapped model requirements?

4. **Per-project OS dependencies**: The runtime/bootstrap split (runtime defines the ceiling;
   bootstrap installs within it) is the proposed resolution. Needs validation against real
   projects with complex dependency graphs.

5. **Rate limit coordination for parallel agents**: When multiple agents share an API quota,
   how do they coordinate? A shared rate limit broker process is one approach. Deferred post-MVP.

6. **Parallelization CLI surface**: Post-MVP, parallel agents will likely require a way to
   address individual agent instances (e.g. `--agent-id`). The current single-instance design
   should not preclude this. Deferred.