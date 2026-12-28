#!/usr/bin/env bash
# Behebt beim Bauen einen Fehler in Kaiju 26.12.27.1 und gibt die Datei für
# "go build -overlay" aus. Das installierte Kaiju bleibt unverändert.
#
# Wächst die Liste der Lampen, legt motionUpload einen neuen Puffer an. Kaiju
# erkennt neue Puffer nur an ihrer Kennung, und die kann von einem gelöschten
# stammen. Dann liest die Grafikkarte aus freigegebenem Speicher, und das Spiel
# hängt mit "failed to wait for frame slot -4". Nach dem Tausch müssen deshalb
# alle Verknüpfungen neu geschrieben werden.
#
# Bei einem Update von Kaiju prüfen, ob das noch nötig ist.
set -euo pipefail
go=${REAL_GO:-go}
dir=$("$go" list -f '{{.Dir}}' kaijuengine.com/rendering)
file=$dir/rigid_motion_vulkan.go
line='		slots[frame] = b'
if [ "$(grep -cxF "$line" "$file")" != 1 ]; then
  echo "tools/engine_fix.sh passt nicht zu dieser Version von Kaiju: $file" >&2
  exit 1
fi
out=${XDG_CACHE_HOME:-$HOME/.cache}/scpcb-engine-fix/$(basename "$(dirname "$dir")")
mkdir -p "$out"
# Erst fertig schreiben, dann umbenennen: Builds können gleichzeitig laufen.
tmp=$(mktemp -d "$out/tmp.XXXXXX")
awk -v line="$line" '{ print } $0 == line { print "\t\tg.invalidateDescriptorCache()" }' "$file" > "$tmp/fixed.go"
printf '{"Replace": {"%s": "%s"}}\n' "$file" "$out/rigid_motion_vulkan.go" > "$tmp/overlay.json"
mv "$tmp/fixed.go" "$out/rigid_motion_vulkan.go"
mv "$tmp/overlay.json" "$out/overlay.json"
rmdir "$tmp"
echo "$out/overlay.json"
