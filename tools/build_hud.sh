#!/usr/bin/env bash
# Setzt Anzeigen und Atem des Spielers in die Stage "Main".
set -euo pipefail
cd "$(dirname "$0")/.."
source tools/env.sh
kaiju run tools/build_hud.lua --project . --stage Main --allow-save
