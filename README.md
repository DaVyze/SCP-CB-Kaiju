# SCP – Containment Breach, Kaiju-Port

Portierung von [SCP – Containment Breach](https://github.com/Regalis11/scpcb)
(Blitz3D) auf die [Kaiju Engine](https://github.com/KaijuEngine/kaiju).
Stand: Etappe 1, ein begehbarer Raum.

## Bauen

Benötigt werden Go, der Befehl `kaiju`, Vulkan und OpenAL.

    source tools/env.sh
    tools/validate.sh
    tools/build.sh             # Entwicklung: build/game
    tools/build.sh --release   # Release: build/game und build/game.dat

Immer `tools/build.sh` statt `kaiju build` verwenden, sonst fehlt der Ton
unter Linux.

Steuerung: WASD laufen, Shift sprinten, Strg ducken, Leertaste blinzeln,
Escape öffnet das Pausenmenü.
F3 blendet die Bildrate ein und aus.

## Prüfen

    cd src && SCPCB_DIR=/pfad/zu/scpcb go test -tags soloud_openal ./...
    tools/playtest.sh          # steuert das Spiel automatisch, unsichtbar (braucht weston; VISIBLE=1 zeigt es)
    STAGE=Start tools/playtest.sh tools/playtest_menu.lua   # klickt durch die Menüs
    tools/playtest_mouse.sh    # Mausblick unter XWayland, braucht KWin

## Raum neu erzeugen

    cd src && go run ./cmd/roomconv -src /pfad/zu/scpcb -room 173_opt -out ../Imports
    tools/build_materials.sh   # übernimmt Neues und Geändertes, Materialien bleiben
    tools/build_stage.sh       # überschreibt die Stage Main

`go.work` gehört zum jeweiligen Rechner und liegt nicht im Repo. Fehlt die
Datei, das Projekt einmal mit `kaiju -openproject .` öffnen.

## Lizenz und Herkunft

Das Original stammt von Joonas Rikkonen („Regalis“) und vielen weiteren
Mitwirkenden, siehe [CREDITS.txt](CREDITS.txt). Es basiert auf Werken der
SCP Foundation (http://www.scp-wiki.net/).

Original und Port stehen unter
[CC BY-SA 3.0](http://creativecommons.org/licenses/by-sa/3.0/), siehe
[LICENSE](LICENSE).

Änderungen gegenüber dem Original: Der Code ist in Go neu geschrieben, Räume
sind nach GLB konvertiert, Lightmaps durch Echtzeitlicht ersetzt. Fehlende
Teile stehen in [docs/placeholders.md](docs/placeholders.md).

## Raytracing und Materialien

Kaiju rechnet Raytracing nur mit seinen Standardmaterialien. Deshalb haben 18 der
19 Raummaterialien (alle außer Glas) keinen Graphen im Material Studio. Das ist
eine bewusste Ausnahme von den Regeln in `AGENTS.md`. Die Texturen stehen in der
Materialdatei, Rauheit und Metall in `Imports/room_orm.png` (grün und blau).
Farbe, Metall und Rauheit an diesen Flächen nicht in der Stage ändern: Kaiju kann
das Spiel dann nicht mehr als Release bauen ("shader data ... file does not exist").
`tools/validate.sh` lässt nur die Materialien aus `tools/stock_materials.txt` ohne
Graph durch. Neue Räume brauchen dort ihre Einträge.

Die Stufen der Option stehen in `rayLevels` in `src/gameplay/settings.go`.

## Menüs

Die Seiten liegen in `Content/UI` und lassen sich im UI Studio bearbeiten, die
Logik steht in `src/gameplay/menu.go`. Die Adresse für „Zum GitHub-Repo“ ist
dort `repoURL`. Ist sie leer, wird der Eintrag ausgegraut.
`tools/build_menu.sh` legt die Stage `Start` und das Pausenmenü neu an.

## Pakete und GitHub

    tools/package.sh           # Windows- und Linux-Paket nach dist/

`.github/workflows/build.yml` prüft jeden Stand auf `dev` und `main` und jeden
Pull Request und baut beide Pakete:

- **Push auf `dev`:** ersetzt das Pre-Release `dev-latest`, ohne neue Version.
- **Tag wie `v0.1.0`:** legt ein eigenes Release an.
- **Sonst:** Die Pakete hängen drei Tage unter "Actions" am jeweiligen Lauf.

Die Tests mit den Originaldateien laufen nur lokal, siehe `SCPCB_DIR` oben.
