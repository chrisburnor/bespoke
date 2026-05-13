#!/bin/bash

# Change ownership of writable dirs to agent user, everything else to root
chown -R agent:agent /workspace/app
chown -R agent:agent /workspace/docs

# Everything else owned by root, agent cannot write it
chown -R root:root /workspace/CLAUDE.md
chown -R root:root /workspace/.claude
chown -R root:root /workspace/.agent

# Drop to agent user and run
CMD=${*:-bash --login}
exec su -s /bin/bash -l agent -c "$CMD"
