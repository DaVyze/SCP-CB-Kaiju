#!/usr/bin/env bash
# Lädt genau die Kaiju-Version, mit der das Projekt entwickelt wird, in den
# angegebenen Ordner. Bei einem Update Version, Prüfsumme und engine.json ändern.
set -euo pipefail
version=26.12.20.1-nightly
sha256=1e7ef46dda7901b1405c7b4474924395d10197cec7afe33c9f6d2528fe4bf336
dir=${1:?Zielordner fehlt}
mkdir -p "$dir"
if ! echo "$sha256  $dir/kaiju" | sha256sum --check --status 2>/dev/null; then
  curl -fsSL --retry 3 -o "$dir/kaiju" \
    "https://github.com/KaijuEngine/kaiju/releases/download/$version/kaiju-linux"
  echo "$sha256  $dir/kaiju" | sha256sum --check
fi
chmod +x "$dir/kaiju"
