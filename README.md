# SCP – Containment Breach, Kaiju-Port

Portierung von [SCP – Containment Breach](https://github.com/Regalis11/scpcb)
(Blitz3D) auf die [Kaiju Engine](https://github.com/KaijuEngine/kaiju).
Stand: Etappe 1, der Vorraum von SCP-173 und sechs Räume dahinter.

## Bauen

Benötigt werden Go, der Befehl `kaiju`, Vulkan und OpenAL.

    source tools/env.sh
    tools/validate.sh
    tools/build.sh             # Entwicklung: build/game
    tools/build.sh --release   # Release: build/game und build/game.dat

Immer `tools/build.sh` statt `kaiju build` verwenden, sonst fehlt der Ton
unter Linux.

Steuerung: WASD laufen, Shift sprinten, Strg ducken, Leertaste blinzeln,
E oder Mausklick drückt den Türknopf, Escape öffnet das Pausenmenü.
F3 blendet die Bildrate ein und aus.

## Prüfen

    cd src && SCPCB_DIR=/pfad/zu/scpcb go test -tags soloud_openal ./...
    tools/playtest.sh          # steuert das Spiel automatisch, unsichtbar (braucht weston; VISIBLE=1 zeigt es)
    tools/playtest.sh tools/playtest_doors.lua         # Türen: Knopf, Bewegung, Kollision
    OPTIONS='{"vsync":false,"rayTracingLevel":0}' tools/playtest.sh tools/playtest_rooms.lua   # Rundgang nach Osten
    # ... mit --params '{"route":"west"}' durch Schleuse und Sackgasse
    # ... mit --params '{"route":"keller"}' die Treppe im Lager hinunter und hinauf
    tools/playtest.sh tools/playtest_locked_door.lua   # verschlossene Tür
    OPTIONS='{"vsync":false,"rayTracingLevel":0}' tools/playtest.sh tools/playtest_grate.lua   # Schritte auf dem Gitter
    STAGE=Start tools/playtest.sh tools/playtest_menu.lua   # klickt durch die Menüs
    tools/playtest_mouse.sh    # Mausblick unter XWayland, braucht KWin

## Räume neu erzeugen

Welche Räume wo stehen, wie hell sie sind und wo Türen sitzen, steht in
`tools/rooms.json`. Für einen weiteren Raum dort einen Eintrag anlegen, das
Modell umwandeln und die Stage neu bauen. Jeder Raum ist 8 × 8 Meter groß.

    cd src && go run ./cmd/roomconv -src /pfad/zu/scpcb -room 173_opt -out ../Imports -replace ../Imports/replacements
    tools/convert_player.sh /pfad/zu/scpcb # Symbole der Anzeigen und Keuchen (braucht ffmpeg und ImageMagick)
    tools/convert_door.sh /pfad/zu/scpcb   # Türmodell, Türtöne, Handsymbol (braucht ffmpeg)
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

## Lampen

Anders als im Original leuchten die Hängelampen selbst, die flachen Leuchten in
der Decke daneben gibt es nicht mehr. Jede Lampe ist ein Objekt `…_lamp2`: Das
Kind `Licht` ist ein Strahler nach unten, `Mesh` enthält Schirm, Birne und Kabel.
Verschiebt man die Lampe, wandert ihr Licht mit. Birne (`room_lampbulb`,
`room_lampbulb_red`) und Kabel (`room_lampcable`) lassen sich im Material Studio
bearbeiten. In `tools/rooms.json` stehen je Raum die Stärke der Lampen (`lamp`),
die Nummern der übrigen Lichter aus dem Original (`keep`) mit ihrer Stärke
(`light`) und schwaches Streulicht (`bounce`).

Kaiju zeichnet nur die 20 Lichter, die der Kamera am nächsten sind. Mehr Lichter
pro Raum lassen die Lampen der Nachbarräume ausfallen.

Lampen scheinen in Kaiju durch Wände, auch Raytracing hält sie nicht ganz auf.
Deshalb schaltet `ZoneLights` (Komponente `game.ZoneLights`) die Lampen aller
Bereiche aus, zu denen vom Spieler aus keine offene Tür führt. Die Bereiche sind
die Kinder `Zone_…` mit der Komponente `game.LightZone` und stehen als `zones` in
`tools/rooms.json`. Ohne Angabe ist ein Raum ein Bereich. Der Test
`TestZonesCannotSeeEachOther` meldet Bereiche, zwischen denen man auch bei
geschlossenen Türen hindurchsehen kann.

## Raytracing und Materialien

Kaiju rechnet Raytracing nur mit seinen Standardmaterialien. Deshalb haben 32 der
36 Raummaterialien (alle außer Glas, Glühbirnen und Lampenkabel) keinen Graphen im Material Studio. Das ist
eine bewusste Ausnahme von den Regeln in `AGENTS.md`. Die Texturen stehen in der
Materialdatei, Rauheit und Metall in `Imports/room_orm.png` (grün und blau).
Farbe, Metall und Rauheit an diesen Flächen nicht in der Stage ändern: Kaiju kann
das Spiel dann nicht mehr als Release bauen ("shader data ... file does not exist").
`tools/validate.sh` lässt nur die Materialien aus `tools/stock_materials.txt` ohne
Graph durch. Neue Räume brauchen dort ihre Einträge.

Die Stufen der Option stehen in `rayLevels` in `src/gameplay/settings.go`.

## Türen

Jede Tür ist ein Objekt mit der Komponente `game.Door` (offen, verschlossen, Weg,
Dauer, Zeit bis zum Zufallen, gekoppelte Tür). Flügel und Knöpfe sind Kinder, die
`Leaf…` und `Button…` heißen. Reichweite, Handsymbol, Meldungsdauer und Töne stehen
am Objekt `Interaction`. Die Orte stehen in `tools/rooms.json`.

## Schleichen

Beim Schleichen wird der Bildrand dunkel und unscharf. Aussehen: `sneak_edge` im
Material Studio, Stärke: Objekt `SneakEdge`.

## Menüs

Die Seiten liegen in `Content/UI` und lassen sich im UI Studio bearbeiten, die
Logik steht in `src/gameplay/menu.go`. Die Adresse für „Zum GitHub-Repo“ ist
dort `repoURL`. Ist sie leer, wird der Eintrag ausgegraut.
`tools/build_menu.sh` legt die Stage `Start` und das Pausenmenü neu an.
Übersetzungen liegen in `src/locale`, je Sprache eine JSON-Datei. Für eine neue
Sprache `en.json` kopieren, etwa nach `fr.json`, und die Werte übersetzen.
`go test ./gameplay` in `src` meldet fehlende Texte.
`tools/build_credits.py` erzeugt die Credits-Seite aus `CREDITS.txt`.

## Pakete und GitHub

    tools/package.sh           # Windows- und Linux-Paket nach dist/

`.github/workflows/build.yml` prüft jeden Stand auf `dev` und `main` und jeden
Pull Request und baut beide Pakete:

- **Push auf `dev`:** ersetzt das Pre-Release `dev-latest`, ohne neue Version.
- **Tag wie `v0.1.0`:** legt ein eigenes Release an.
- **Sonst:** Die Pakete hängen drei Tage unter "Actions" am jeweiligen Lauf.

Die Tests mit den Originaldateien laufen nur lokal, siehe `SCPCB_DIR` oben.
