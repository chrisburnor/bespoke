FROM node:20-slim

RUN apt-get update && apt-get install -y vim

# Install Claude Code (swap this block to change agents)
RUN npm install -g @anthropic-ai/claude-code

# Create an unprivileged agent user
RUN useradd -m agent
WORKDIR /workspace

COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh
ENTRYPOINT ["/entrypoint.sh"]
