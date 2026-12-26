# Zufallskarte: Umsetzungsplan

> **For agentic workers:** REQUIRED SUB-SKILL: superpowers:executing-plans.

**Ziel:** Jeder Seed ergibt eine eigene, vollständig begehbare Karte.

**Aufbau:** Ein reines Go-Paket `level` macht aus Seed und Raumvorlagen einen Plan.
`gameplay` baut damit die eingelesene Stage um, bevor sie geladen wird. Die
Vorlagen stehen als Komponenten an den Räumen in `Main.stage`.

**Entwurf:** `docs/superpowers/specs/2026-12-26-zufallskarte-design.md`

## Für alle Aufgaben

- Tests zuerst, sie müssen einmal fehlschlagen. Commits englisch, ohne Session-Link.
- `tools/validate.sh` vor und nach jeder Stage-Änderung, keine neuen Ausnahmen.
- Eigener Zufallsgenerator (`math/rand/v2`, PCG, gespeist aus dem Seed). Keine
  Schleifen über Go-Maps, denn deren Reihenfolge wechselt.

## Besonders prüfen

- Seed 0, der höchste Seed und verschiedene Schreibweisen: gleiche Karte bei jedem Lauf
- „Neues Spiel" zweimal nacheinander: keine Reste der alten Karte
- Aufzüge, Endlosflur SCP-970 und SCP-860 in allen vier Drehungen
- Kopierte Flure: eigene Türen und Lichtbereiche statt die des Originals
- Release-Build und Browser: Umbau klappt auch mit `RawDataBinding`

## Aufgabe 1: Generator

Dateien: `src/level/level.go`, `src/level/level_test.go`

    type Shape int // End, Straight, Corner, Tee, Cross
    type Box struct{ Min, Max [3]float32 } // im Raum, in Metern
    type Template struct {
        Name string; Shape Shape; Zone int // 1 bis 3, 0 = jede
        Unique, Fixed bool; Exits [4]bool; Boxes []Box
    }
    type Placement struct{ Template, Copy, X, Z, Yaw int }
    type Border struct{ X, Z float32; Yaw int }
    type Plan struct{ Rooms []Placement; Doors []Border }
    type Seed uint64 // 60 Bit
    func Generate(seed Seed, templates []Template) (Plan, error)
    func RandomSeed() Seed

Ablauf: Gänge je Zone nach dem Muster des Originals, Formen zählen, besondere Räume
zuerst setzen, Rest mit gewöhnlichen füllen, bei Überschneidung nächster Versuch.

- [x] Tests: 1000 Seeds liefern je alle `Unique`-Räume genau einmal, jeder Ausgang hat
      einen Nachbarn, alles hängt zusammen, keine zwei `Boxes` schneiden sich, Zonen stimmen
- [x] Test: gleicher Seed, gleicher Plan. Ein fest eingetragener Plan-Hash fällt auf,
      wenn sich Karten zu alten Seeds ändern
- [x] Umsetzen, Zeit je Karte unter 0,5 s, Commit

## Aufgabe 2: Räume beschreiben sich selbst

Dateien: `src/gameplay/room_template.go`, `tools/build_stage.lua`, `tools/rooms.json`,
`src/gameplay/room_template_test.go`

- Komponente `game.RoomTemplate{Shape, Zone, Unique, Fixed, Exits}` an jedem Raum
- `game.Door` erhält `Room engine.EntityId` und `Border bool` (gewöhnliche Tür auf der Feldgrenze)
- Belegter Platz = Lichtbereiche des Raums, weitere Kästen über `space` in `rooms.json`

- [ ] Test: Belegter Platz deckt die Geometrie jedes Raums ab (von tools/room_space.py gemessen, noch nicht als Test)
- [ ] Test: Ausgänge der Vorlage stimmen mit den begehbaren Ausgängen überein (noch nicht als Test)
- [x] Stage neu bauen, Wert im Editor-Format ändern, speichern, neu laden, zurücksetzen, Commit

## Aufgabe 3: Umräumen vor dem Laden

Dateien: `src/gameplay/arrange.go`, `src/gameplay/arrange_test.go`, `src/gameplay/stage.go`,
`src/gameplay/lights.go`

    func Templates(s *stages.Stage) []level.Template
    func Arrange(s *stages.Stage, plan level.Plan) error
    func SwitchStage(host *engine.Host, id string, seed *level.Seed) // nil = Stage unverändert

- Türen, Aufzüge und Lichtbereiche wandern mit ihrem Raum, `Border`-Türen kommen neu nach `plan.Doors`
- Kopien über `stages.RegenerateEntityIdsAndRewriteReferences`
- `LightZone` rechnet ihre Drehung ein, Bereiche gleichen Namens in zwei Kopien bleiben getrennt

- [ ] Test: Der Plan der festen Karte ergibt wieder dieselben Positionen (noch nicht als Test)
- [ ] Test: beide Datenformen (`DataBinding`, `RawDataBinding`) ergeben dasselbe (einmal von Hand verglichen (9119 Objekte gleich), noch nicht als Test)
- [ ] Test: für 20 Seeds hat jede Tür auf beiden Seiten einen Lichtbereich (noch nicht als Test)
- [x] Umsetzen, Commit

## Aufgabe 4: Im Spiel prüfen

Dateien: `tools/playtest_seed.lua`, `tools/playtest.sh` (`SEED=…`)

- [x] Drei Seeds: durch die ersten Räume laufen, Aufzug fahren, SCP-970 und SCP-860 betreten
- [x] Bilder von Türen, Schatten und Raumübergängen in allen vier Drehungen
- [x] Gefundene Fehler mit Test beheben, Commit

## Aufgabe 5: Seite „Neues Spiel" mit Seed

Dateien: `Content/UI/NewGameMenu.kui`, `PauseMenu.kui`, `src/level/seed.go`, `src/gameplay/menu.go`,
Übersetzungen in `src/locale`

    func ParseSeed(text string) (Seed, error) // Crockford Base32, höchstens 12 Zeichen
    func (s Seed) String() string             // K7M2-9QXD-4T1B

- [x] Test: Klein- und Großschreibung, O/I/L, Striche; U, Sonderzeichen und 13 Zeichen sind Fehler
- [x] Seite mit gewürfeltem Seed, „Neu würfeln", „Starten", „Zurück"; Pausenmenü mit „Seed: …"
- [x] Playtest: Seed eintippen, starten, im Pausenmenü wiederfinden, Commit

## Aufgabe 6: „Explorer" (Do not hurt me)

Dateien: `src/options/options.go`, `Content/UI/NewGameMenu.kui`, `src/gameplay/menu.go`

    func Harmless() bool // SCP-173 fragt das später ab

- [x] Test: letzte Wahl wird gespeichert, alte Optionsdateien ergeben „aus"
- [x] Umsetzen, Bild der Seite in beiden Sprachen, Commit

## Aufgabe 7: Abschluss

- [ ] Alle Go-Tests, alle Playtests auf der festen Karte, `tools/validate.sh` (von den langen Strecken (playtest_routes.lua) nach SCP-173 nur vier wiederholt)
- [x] Release-Build außerhalb des Projektordners starten, Browser-Version starten
- [ ] Ladezeit und Bildrate mit fester und gewürfelter Karte vergleichen (offen, die Grafikkarte war belegt)
- [x] `docs/placeholders.md`, `docs/SPIELEN.txt` und beide READMEs nachziehen, Commit
