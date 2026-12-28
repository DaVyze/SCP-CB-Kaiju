#!/usr/bin/env bash
# Baut die Pakete zum Weitergeben nach dist/: Windows (zip), Linux (tar.gz) und
# Browser (zip, index.html liegt oben, wie es z. B. itch.io verlangt).
# Aufruf: tools/package.sh [Version]
set -euo pipefail
cd "$(dirname "$0")/.."
source tools/env.sh
version=${1:-$(git describe --tags --always)}
version=${version//\//-}
tools/build.sh --release
kaiju build --project . --target web --release
rm -rf dist
engine=$(cd src && go list -m -f '{{.Dir}}' kaijuengine.com)
for os in windows linux web; do
  out=dist/scpcb-$version-$os
  mkdir -p "$out/Lizenzen"
  cp LICENSE CREDITS.txt docs/SPIELEN.txt "$out/"
  cp docs/lizenzen/Kaiju.txt "$out/Lizenzen/"
  cp "$engine/box3d/LICENSE" "$out/Lizenzen/Box3D.txt"
  cp "$engine/integration_testing/html/fonts/LICENSE-OpenSans.txt" "$out/Lizenzen/OpenSans.txt"
  cp "$(go env GOROOT)/LICENSE" "$out/Lizenzen/Go.txt"
done
cp build/game.dat "dist/scpcb-$version-windows/"
cp build/game.dat "dist/scpcb-$version-linux/"
cp build/web/* "dist/scpcb-$version-web/"
cp build/game "dist/scpcb-$version-linux/scpcb"
# Unter Windows spielt Kaiju den Ton selbst ab, OpenAL ist dort nicht nötig.
overlay=$(cd src && ../tools/engine_fix.sh)
(cd src && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -overlay "$overlay" -trimpath \
  -ldflags '-H windowsgui -s -w' -o "../dist/scpcb-$version-windows/scpcb.exe" .)
sed -i 's/$/\r/' "dist/scpcb-$version-windows/SPIELEN.txt" "dist/scpcb-$version-web/SPIELEN.txt"
cd dist
zip -qr "scpcb-$version-windows.zip" "scpcb-$version-windows"
tar czf "scpcb-$version-linux.tar.gz" "scpcb-$version-linux"
(cd "scpcb-$version-web" && zip -qr "../scpcb-$version-web.zip" .)
ls -lh ./*.zip ./*.tar.gz
