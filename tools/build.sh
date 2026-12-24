#!/usr/bin/env bash
# Baut das Spiel mit OpenAL-Ton nach build/scpcb.
set -euo pipefail
cd "$(dirname "$0")/.."
source tools/env.sh
cd src
go build -tags soloud_openal -o ../build/scpcb .
