#!/usr/bin/env bash
# Setzt Anzeigen und Atem des Spielers in eine Stage mit Spieler, ohne Angabe "Main".
set -euo pipefail
cd "$(dirname "$0")/.."
source tools/env.sh
kaiju run tools/build_hud.lua --project . --stage "${1:-Main}" --allow-save
