#!/usr/bin/env bash
# setup.sh — post_init script for the multi-repo template.
# Runs once after lab creation (via the post_init mechanism) to make all
# helper scripts in scripts/ executable. setup.sh itself is already
# executable (written with 0o755 by the template engine).
set -euo pipefail

chmod +x "$(dirname "$0")"/*.sh
echo "repolab: multi-repo analysis scripts are ready in scripts/"
