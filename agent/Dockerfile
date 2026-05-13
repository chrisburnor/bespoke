FROM node:20-slim

RUN apt-get update && apt-get install -y vim

# Install Claude Code (swap this block to change agents)
RUN npm install -g @anthropic-ai/claude-code

# Create an unprivileged agent user
RUN useradd -m agent
WORKDIR /workspace

# Could instead install: aider, continue, opencode, etc.
# RUN pip install aider-chat

COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh
ENTRYPOINT ["/entrypoint.sh"]
