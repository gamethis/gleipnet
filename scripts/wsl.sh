#!/bin/bash
# Run a command in this repo under WSL Debian's Go toolchain.
# Windows Smart App Control blocks unsigned Go test binaries, so every
# test, lint and build runs here instead (ADR-0008).
#
# From the repo root in Git Bash on Windows:
#   MSYS_NO_PATHCONV=1 wsl -d Debian --cd "$(pwd -W)" -- bash scripts/wsl.sh 'go tool -modfile=tools/go.mod task ci'
set -u
export PATH="$HOME/sdk/go/bin:$HOME/go/bin:/usr/local/bin:/usr/bin:/bin" GOTOOLCHAIN=local GOFLAGS=-modcacherw
cd "$(dirname "$(readlink -f "$0")")/.." || exit 1
eval "$@"
