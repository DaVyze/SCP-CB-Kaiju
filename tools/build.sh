#!/usr/bin/env bash
# Baut das Spiel mit OpenAL-Ton nach build/. Argumente gehen an "kaiju build",
# zum Beispiel --release.
set -euo pipefail
cd "$(dirname "$0")/.."
source tools/env.sh
REAL_GO=$(command -v go); export REAL_GO
PATH="$PWD/tools/gobin:$PATH" kaiju build --project . "$@"
go version -m build/game | grep -q soloud_openal || { echo "Build enthält kein OpenAL" >&2; exit 1; }
