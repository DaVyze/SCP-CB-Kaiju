#!/usr/bin/env bash
# Kompiliert Engine und Spiel vorab. Kaiju bricht seine eigene Prüfung nach
# 30 Sekunden ab, das reicht auf langsamen Rechnern beim ersten Mal nicht.
set -euo pipefail
cd "$(dirname "$0")/.."
source tools/env.sh
# Dieser erste Lauf darf abbrechen, er entpackt nur das Engine-SDK. Die echte
# Prüfung kommt danach.
kaiju validate --project . >/dev/null 2>&1 || true
version=$(sed -n 's/.*"version": *"\([0-9a-f]*\)".*/\1/p' engine.json)
sdk=${XDG_CACHE_HOME:-$HOME/.cache}/Kaiju/SDKs/$version
[ -d "$sdk" ] || { echo "Engine-SDK fehlt: $sdk" >&2; exit 1; }
[ -e go.work ] || go work init ./src "$sdk"
cd src
CGO_ENABLED=0 go build -tags=debug ./...
