FROM debian:trixie-slim

RUN apt-get update && apt-get install -y vim

# Install Claude Code (swap this block to change agents)
RUN npm install -g @anthropic-ai/claude-code

# Create an unprivileged agent user
RUN useradd -m agent
WORKDIR /workspace

# entrypoint.sh is bind-mounted at /runtime/entrypoint.sh by docker-compose, so
# edits on the host take effect without rebuilding the image.
ENTRYPOINT ["/runtime/entrypoint.sh"]
