# Bespoke

Bespoke is a generic agentic coding environment designed for flexibility, reproducability, and encapsulation. 

## Goals

Most guides and default setups for agentic coding assume a naive 'hobbyist' setup where the agent runs locally with all the access and privileges of the host users. In addition to the security concerns of having an agent that potentialy has access to personal information, this is practice makes for a very tight coupling between the LLM model, the agent running the model, the project being operated on, and the user running it. The goal of bespoke is to professionalize this setup for both solo developers and teams. Whether for a solo developer or team, the project should allow for common re-use while also allowing inviduals to include their own commands and prompts and personas and allowing for customization per-project.

Non-Goals
- Create a general purpose agent. This project is not for giving agents access to email, messaging, social accounts, documnts, etc. 
- Any sort of GUI. This is a purely command line system

### Requirements
 - Containerization: The agent must run inside a docker container
 - Reusability: The user must be able to mount a local repository onto the agent container to work on without needing to build up a new container for each project. However, it should be possible for the user to configure a specific container setup for individual projects if desired.
 - Paralleliztion: Multiple agents should be able to work on the same project at the same time by checking out their own working branch and then creating a PR to be reviewed before merging in.
 - Oversight: The human should be able to review all working branch code before being merged in
 - Agent Agnosticism: the project repository should not know or care whether or which agent or model is used to develop on it. It is ok for the repo to have an docs/ directory that has files that give context to all project developers (human or agent) on how the project is structured, milestones, decisions, best practices, etc, but these should not refer to or be dependent on particular agent or model. This would by default life in docs/ directory with files like docks/design.md or docs/agents.md (or even better if this is called something like docs/best_practices.md)
 - Model Agnosticism: the agent should be configurable to different LLM models for benchmarking and flexibility (some customers and users may require certain models or certain classes of models - open weight, local, american, non-chinese, etc) 
 - Planning: The system should be able to help the user take a broad prompt and turn it into discrete tasks without trying to execute the single broad prompt in a single giant step that takes an hour to run, burns through a few hundred thousand tokens and then still fails due to rate limiting or context window limits.
 - Self Diagnosis: The agent shoudl be able to diagnose when it is stuck and not keep going in loops trying to fix a problem but should instead flag to the user that the prompt is more complex than expected or not possible in a reasonable amount of time/tokens.
 - Information Source configuration: It should be possible to point the agent to, by default, only look for information from specified sources, like docs.rs or readthedocs.org. This prevents the agent from getting confused by random medium or blog posts it finds online that often point to different versions of the software. It should be possible to configure the agent to run in an 'architect' mode that can look beyond this but most of the time, the agent should stick to the existing package versions and docs unless otherwise specified.
 - Prompt Queue: It should be possible to pre-define a series of prompts that the agent chooses from when working once it has completed its workflow for the last prompt.
 - Rate Limiting: the agent should pause when it is getting close to rate limits and not fail prompts because it has gone over rate limits. When it gets to the threshold, it should pause, inform the user, and wait until the rate limit is refreshed.
 - Context Insight and Control: the user should be able to see the stored context, internal prompts, etc and be able to exert some degree of control on those internals: trigger 'dreaming' to clean up and compress context, prune context from previous decisions, etc.

## Design

The design of the system

### Tools

The tools and libraries to use

#### Task Execution
Taskfile is an excellent tool for defining generic command line tasks. The taskfile should allow users to run commands like:
```
$ task run:~/dev/myproject
$ task shell:~/dev/myproject
$ task run:my-rust-dev-container:~/dev/myrustproject
```

to run the agent or load the shell in the container for the project.

#### Container
The agent should run in docker with a dockerfile. The shell should be able to load quality of life files from agent/home into /home/agent on the container and the project should run in /workspace on the container with the project directory loaded into /workspace/src and the working directory into /workspace/work

#### Agents
The tools should suppor the following agents:
1. claude code (default)
2. codex cli
3. hermes

#### Model routing
OpenRouter seems like the default for supporting multiple models.

## Open Questions
1. Are there any other agents that should be considered for support? OpenAssistant seems quite promising but looks to be abandoned as the last commit was 3 years ago.
2. Are there there alternatives to Openrouter that should be considered.
3. How to handle the need for specific projects to have their own OS level dependencies. A rust game will have vastly different OS level libraries that it requires than a rust web server. Yet I also don't want the user to have to create a new docker container every single time they load up a new rust project.
4. How to handle code review. Are there command line tools that the user could use to review, accept, edit, and return for feedback when the agents are done with a work item and are submitting it for review
5. GUI applications. The container probably needs a gui even though its running headless because the applications within it will often have GUIs that the agents should be able to run and test from
6. Are there frameworks or other tools out there that do some of this already. I saw langchain for planning that seems to do some of this. Perhaps there are other tools as well that should be integrated.
