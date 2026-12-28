#!/usr/bin/env bash
# Lädt genau die Kaiju-Version, mit der das Projekt entwickelt wird, in den
# angegebenen Ordner. Bei einem Update Version, Prüfsumme und engine.json ändern.
set -euo pipefail
version=26.12.27.1-nightly
sha256=5fe681e97bf48b0fe78ccee3340a621556abbab89b43171defb2c19ebd3468d6
dir=${1:?Zielordner fehlt}
mkdir -p "$dir"
if ! echo "$sha256  $dir/kaiju" | sha256sum --check --status 2>/dev/null; then
  curl -fsSL --retry 3 -o "$dir/kaiju" \
    "https://github.com/KaijuEngine/kaiju/releases/download/$version/kaiju-linux"
  echo "$sha256  $dir/kaiju" | sha256sum --check
fi
chmod +x "$dir/kaiju"
