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

---

## Core Concepts

Bespoke is built around three decoupled concepts. Understanding their separation is essential to
understanding the design.

### Runtime

A runtime defines the container topology that the agent executes inside. This is the infrastructure
layer: what OS packages are available, how containers are networked, how the workspace is mounted.
A runtime is defined by a `Dockerfile` and optionally a `docker-compose.yml`.

The runtime answers: *what does the execution environment look like?*

The runtime has no knowledge of agents, models, or projects. It defines a ceiling of what is
available; the bootstrap script (defined in the profile) installs within that ceiling for a
specific repository.

### Profile

A profile defines how Bespoke behaves when working in a given context: which agent and model to
use, where to find documentation and initialization scripts, what information sources the agent is
allowed to consult, and which runtime to use.

The profile answers: *how does the agent work in this context?*

A profile references a runtime but is otherwise independent of it. Profiles can be host-managed
(stored in `$BESPOKE_HOME`) or project-managed (stored in the repository itself as
`.bespoke/profile.toml`).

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
bespoke run [--profile <name>] <repo-path>
             │                  │
             │                  └── repo: mounted at /workspace/src
             └── profile: agent, model, docs path, bootstrap path
                          └── runtime: container topology
```

---

## Requirements

### Security and Isolation

- The agent must run inside a container with the minimum privileges needed to do its job.
- The bootstrap script runs as a higher-privilege user than the agent user, allowing it to install
  OS-level dependencies that the agent itself cannot modify.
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
- Bootstrap runs inside the runtime as a privileged user, separate from the agent user.

### Parallelization

- Multiple agents should be able to work on the same repository simultaneously.
- Each agent works on its own branch and submits work for review before merging.
- VCS integration (branching, PR creation) is a profile-level optional feature, not a core
  assumption. Repositories without VCS simply have agents work in the directory directly.

### Oversight

- All agent-produced work on working branches must be reviewable by a human before merging.
- The system should support structured escalation: when an agent is stuck, it flags to the user
  rather than looping indefinitely.

### Agent and Model Agnosticism

- The repository must not know or care which agent or model is being used.
- The profile specifies the agent and model; the repository sees only a developer doing work.
- The agent is configurable to any supported LLM via OpenRouter or direct API, to support
  requirements around open-weight models, local models, or models meeting specific compliance
  criteria (e.g. non-cloud, non-Chinese, American-hosted).

### Planning

- Bespoke should help users decompose broad prompts into discrete tasks before execution.
- A single broad prompt should not be executed as one giant agent run that risks hitting context
  window limits, rate limits, or producing unreviewed bulk changes.

### Escalation (replaces "Self Diagnosis")

- Agents must have a configurable maximum retry count and token budget per task.
- When a task exceeds its budget or retry count, the agent escalates to the user with a structured
  report rather than continuing to attempt the task.
- The agent does not need to "understand" that it is stuck — it needs defined stop conditions and
  a structured output format for escalation.

### Information Source Control

- Agents should by default only consult a configured list of authoritative documentation sources
  (e.g. `docs.rs`, `readthedocs.org`) to avoid confusion from blog posts or outdated third-party
  guides.
- An "architect mode" allows broader information access for planning and research tasks.
- Source configuration is defined in the profile and can be overridden per invocation.

### Prompt Queue

- A series of prompts can be pre-defined and queued; the agent works through the queue after
  completing each task.
- The queue is defined in the profile or passed at invocation time.

### Rate Limiting

- The agent pauses when approaching configured rate limit thresholds and informs the user.
- For parallel agents sharing an API quota, rate limit coordination is a profile-level concern.
- The agent never fails a task due to an unhandled rate limit error.

### Context Insight and Control

- The user can inspect stored context, internal prompts, and agent state.
- The user can trigger context compression ("dreaming"), prune prior decisions, and otherwise
  manage context as a first-class operation.

### Audit Trail

- Each agent session produces a structured log of actions taken, decisions made, and tokens
  consumed.
- Logs are stored per-session and associated with the profile and repository.

### Cost Controls

- A per-session and per-task token/cost budget can be configured in the profile.
- Hitting the budget triggers escalation, not silent failure.

---

## Configuration

### Directory Structure

```
$BESPOKE_HOME/               # default: ~/.config/bespoke
  config.toml                # global defaults
  profiles/                  # host-managed profiles
    <profile-name>/
      profile.toml
  runtimes/                  # runtime definitions
    <runtime-name>/
      Dockerfile
      docker-compose.yml     # optional
```

Within a repository, a project-managed profile lives at:

```
<repo-root>/
  .bespoke/
    profile.toml             # project-managed profile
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

When `bespoke run` is invoked, the active profile is resolved in this order:

1. `--profile <name>` CLI flag
2. `.bespoke/profile.toml` in the repository directory
3. `$BESPOKE_HOME/profiles/<inferred-name>/profile.toml` if a matching host-managed profile exists
4. Global defaults from `$BESPOKE_HOME/config.toml`

### Configuration Schema (draft)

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
# profile.toml — profile-level configuration
runtime = "rust-base"          # references $BESPOKE_HOME/runtimes/rust-base/
agent = "claude-code"
model = "anthropic/claude-sonnet-4-5"  # OpenRouter format, or direct API

[bootstrap]
path = "./bootstrap.sh"        # relative to repo root

[docs]
path = "./docs"
allowed_sources = ["docs.rs"]  # overrides global

[cost]
session_token_budget = 50000   # overrides global
```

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
bespoke runtime new <name>         # scaffold a new runtime
bespoke profile new <name>         # scaffold a new profile
```

**Execution** — running agents or opening shells:

```
bespoke run [--profile <name>] [--agent <agent>] [--model <model>] <repo-path>
bespoke shell [--profile <name>] <repo-path>
```

### Workspace Layout (inside the runtime)

```
/workspace/
  src/      # repo mounted here (read-write)
  work/     # agent working directory
/home/agent/
  # quality-of-life dotfiles loaded from the runtime definition
```

### Supported Agents

1. Claude Code (default)
2. Codex CLI
3. Hermes

### Model Routing

OpenRouter is the default integration for multi-model support. Direct API access to Anthropic,
OpenAI, and other providers should also be supported for users with compliance requirements around
data routing.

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
   runtime is one approach. Needs investigation.

3. **OpenRouter alternatives**: Are there alternatives to OpenRouter worth supporting natively,
   particularly for users with on-premises or air-gapped model requirements?

4. **Per-project OS dependencies**: The runtime/bootstrap split (runtime defines the ceiling;
   bootstrap installs within it) is the proposed resolution. Needs validation against real
   projects with complex dependency graphs.

5. **Rate limit coordination for parallel agents**: When multiple agents share an API quota,
   how do they coordinate? A shared rate limit broker process is one approach. Deferred post-MVP.

6. **Agent vs Bespoke Orchestration**: A number of the requirements including cost controls, audit trail, context insight, prompt queue, information source control, escalation, planning, and oversight are more properly owned and handled by the agents themselves (or whatever system is used inside the runtime to orchestrate them). It is worth calling these requirements out explicitly as they are requirements of the user, but they are not properly requirements of bespoke itself. Exactly where this line is drawn and how bespoke enables these requirements is an open quesiton.

7. **Default Configurations File location**: Where and how should the application define the defaults for Dockerfiles, .vimrc, .zshrc, .zsh_profile, .claude.md, entrypoint.sh, docker-compose.yaml, and all the other non-code files that are used.
