#!/usr/bin/env bash
# Prüft das Projekt mit Kaiju und kennt die freigegebenen Ausnahmen.
set -euo pipefail
cd "$(dirname "$0")/.."
source tools/env.sh
out=$(mktemp); trap 'rm -f "$out"' EXIT
kaiju validate --project . </dev/null >"$out" || true # meldet Ausnahmen als Fehler, validate.py entscheidet
python3 -I tools/validate.py <"$out"
python3 -I tools/check_frames.py
python3 -I tools/check_items.py
