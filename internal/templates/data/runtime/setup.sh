#!/usr/bin/env bash
# setup.sh
#
# Optional environment setup, sourced by entrypoint.sh before the agent command
# runs. Use this for things like starting Xvfb for headless GUI testing, exporting
# environment variables, or any other one-shot setup the runtime requires.
#
# This default is a no-op that just announces it ran, so you can confirm the
# entrypoint is sourcing it correctly.

echo "setup.sh ran"
