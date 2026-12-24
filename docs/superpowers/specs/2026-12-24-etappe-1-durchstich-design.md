# Etappe 1: Durchstich – Entwurf

Status: freigegeben am 2026-12-24

## Absicht

SCP – Containment Breach (Blitz3D, `../scpcb`) wird zur Kaiju Engine portiert.
Etappe 1 bringt einen Originalraum spielbar in Kaiju und klärt damit die
technischen Risiken, bevor der große Umbau beginnt.

Folge-Etappen (jeweils eigener Entwurf):

2. Grundspiel: alle Assets, Kartengenerator, Türen, Inventar, Speichern, Menü
3. Inhalte: NPCs, dann Raum-Events

## Entscheidungen des Nutzers

- Das Licht muss nicht 1:1 übernommen werden, Modernisierung ist erwünscht.
- SCP-173 ist vorerst ein Platzhalter.
- GLB ist das bevorzugte Modellformat.
- Was sich nicht leicht konvertieren lässt, darf ein Platzhalter sein.
- Verwendet wird der installierte Befehl `kaiju`, nicht der veraltete
  Kaiju-Quelltext auf dem PC.
- Ton läuft unter Linux über OpenAL (Build-Tag `soloud_openal`).
- Git-Autor: DaVyze <davyze@proton.me>, nur lokal in diesem Repo gesetzt.
- Spielverhalten originalgetreu, offensichtliche Fehler werden behoben, Go als
  Sprache, eigenes Repo, `scpcb` bleibt unverändert.

## Ziele (Abnahme)

1. Ein Kommando wandelt `GFX/map/173_opt.rmesh` in GLB plus Raumdaten um.
2. Der Raum erscheint in Kaiju mit Originaltexturen und neuem Echtzeitlicht.
3. Laufen, Sprinten mit Ausdauer, Ducken und Umsehen funktionieren; Wände und
   Boden halten den Spieler auf.
4. Blinzeln funktioniert automatisch und per Leertaste, mit Anzeige.
5. Schritte sind hörbar, ein Umgebungston kommt aus der richtigen Richtung.
6. Ein neutraler Platzhalter steht für SCP-173 im Raum (ohne KI).
7. `kaiju validate` meldet keine Fehler, ein Build für Linux startet.

## Nicht in Etappe 1

Weitere Räume im Spiel, Türen, Gegenstände, NPC-Verhalten, Events, Menü,
Speichern, animierte Modelle, Windows-Build, Veröffentlichung.

## Darf nicht passieren

- Änderungen an `../scpcb`
- Raumgeometrie von Hand nachbauen, statt sie zu konvertieren
- Unmarkierte Platzhalter: jeder steht in `docs/placeholders.md`

## Ansätze

- **Eigener Konverter in Go nach GLB (gewählt):** wiederholbar für alle Räume,
  testbar, gleiche Sprache wie das Spiel. Erfordert einen eigenen Leser für
  `.rmesh`, dessen Aufbau aber bekannt ist.
- **Konvertierung über Blender-Skripte:** praktisch für Modelle, aber ein
  weiteres Werkzeug, und `.rmesh` müsste trotzdem selbst gelesen werden.
- **`.rmesh` direkt im Spiel laden:** kein Zwischenschritt, aber die Räume wären
  im Kaiju-Editor nicht bearbeitbar.

## Befunde

- 111 der 112 Dateien in `GFX/map` ließen sich mit einem Testskript vollständig
  lesen. Ausnahme ist `room2.rmesh` mit 0 Byte.
- `173_opt.rmesh` enthält fast alles, was das Format bietet: 24.310 Eckpunkte,
  12.670 Dreiecke, 47 Modelle, 9 Lichter, 8 Wegpunkte, 1 Tonquelle,
  3 Triggerboxen, 1 unsichtbare Kollision, 1 transparente Fläche.
- `kaiju` importiert laut eigener Hilfe GLB/glTF (`assets.plan_import`) und
  verwendet `.ogg` für Musik.
- Die GLB-Metadaten decken laut Hilfe nur Box-Kollision ab. Räume brauchen
  Mesh-Kollision, die laut Doku in der Engine vorhanden ist.

## Aufbau

- **Konverter** (`tools/`): liest `.rmesh`, schreibt GLB und eine JSON-Datei mit
  Lichtern, Tonquellen, Wegpunkten, Triggern und Modellpositionen. Lightmaps
  werden weggelassen, Vertexfarben bleiben erhalten. Er rechnet Maßstab und
  Koordinatensystem um.
- **Raum:** bearbeitbare Stage mit einzeln benannten Objekten. Lichter
  übernehmen Position und Farbe des Originals, die Stärke wird neu abgestimmt.
- **Modelle:** `.x`/`.b3d` erscheinen als graue Boxen an der richtigen Stelle.
- **Spieler, Blinzeln, Schritte, Tonquelle:** Go-Komponenten in `src/gameplay`
  mit im Editor einstellbaren Werten.

## Verhalten nach Original

Das Original rechnet mit 70 Takten pro Sekunde (`FPSfactor`). Werte werden in
Sekunden umgerechnet.

- Gehen 0,018 Einheiten pro Takt, Sprint 2,5-fach
- Ausdauer 0–100, Sprint kostet 0,4 pro Takt; bei 0 fällt sie auf -20
- Blinzelabstand auf „Normal“ 455–665, Abbau 0,6 pro Takt (etwa 11–16 s)
- Ein Blinzeln dauert 20 Takte (etwa 0,3 s), gehaltene Taste hält die Augen zu
- Spielerkörper: Radius 0,15 / 0,30 Einheiten

Übrige Werte (Ducken, Kamera, Nebel) liest der Umsetzer aus `Main.bb`.

## Risiken

| Risiko | Umgang |
|---|---|
| Mesh-Kollision klappt nicht wie erwartet | zuerst prüfen, sonst Boxen |
| Ton unter Linux ist ohne OpenAL stumm | immer mit `soloud_openal` bauen, früh prüfen |
| Bisher nur Nightly-Versionen gefunden | Engine-Version im Projekt festschreiben |

## Tests

- Konverter: Unit-Tests mit kleinen, selbst erzeugten `.rmesh`-Daten sowie ein
  Lauf über alle Originalräume
- Blinzeln und Ausdauer: Unit-Tests der Logik ohne Engine
- Raum: gerenderte Bilder, Startprobe des Builds, Spieltest durch den Nutzer

## Lizenz

Der Port steht unter CC BY-SA 3.0. `LICENSE`, `CREDITS` (aus `Credits.txt`) und
ein Hinweis auf Original und Änderungen kommen ins Repo.

## Dem Umsetzer überlassen

Dateinamen, Paketaufteilung, Aussehen der Blinzelanzeige, Lichtabstimmung.
