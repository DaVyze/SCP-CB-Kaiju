#!/usr/bin/env bash
# Lädt genau die Kaiju-Version, mit der das Projekt entwickelt wird, in den
# angegebenen Ordner. Bei einem Update Version, Prüfsumme und engine.json ändern.
set -euo pipefail
version=26.12.24.1-nightly
sha256=1f604fccb786b2db713e8ae3e9e6f680c98f836f388aa0b5f9b1c861fc743370
dir=${1:?Zielordner fehlt}
mkdir -p "$dir"
if ! echo "$sha256  $dir/kaiju" | sha256sum --check --status 2>/dev/null; then
  curl -fsSL --retry 3 -o "$dir/kaiju" \
    "https://github.com/KaijuEngine/kaiju/releases/download/$version/kaiju-linux"
  echo "$sha256  $dir/kaiju" | sha256sum --check
fi
chmod +x "$dir/kaiju"
