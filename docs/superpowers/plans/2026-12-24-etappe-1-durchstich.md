# Etappe 1: Durchstich Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Der Originalraum `173_opt.rmesh` ist in Kaiju begehbar, mit Blinzeln, Ton und Platzhaltern.

**Architecture:** Ein Go-Konverter liest `.rmesh` und schreibt GLB plus JSON. Ein Lua-Skript baut daraus eine bearbeitbare Stage. Die Spiellogik liegt als reines Go in `src/sim` (ohne Engine testbar), dünne Komponenten in `src/gameplay` binden sie an Kaiju.

**Tech Stack:** Go 1.27.5, Kaiju (installierter Befehl, SDK im Projekt festgeschrieben), Box3D, OpenAL, Lua.

**Spec:** `docs/superpowers/specs/2026-12-24-etappe-1-durchstich-design.md`

## Global Constraints

- `../scpcb` wird nur gelesen, nie verändert.
- Immer mit Build-Tag `soloud_openal` bauen.
- Engine-Version steht in `engine.json` (`mode: managed`) und bleibt fest.
- Kaiju braucht Go 1.27.5; `tools/env.sh` stellt es bereit.
- Raumgeometrie wird konvertiert, nie von Hand nachgebaut.
- Jeder Platzhalter steht in `docs/placeholders.md`.
- Zahlenwerte des Originals gelten pro Takt bei 70 Takten/s.
- Lizenz CC BY-SA 3.0. Commits auf einem Arbeitsbranch, nicht auf `main`.

## Review Focus

- Beschädigte oder leere `.rmesh` (z. B. `room2.rmesh`): Fehlermeldung mit Dateiname, kein Absturz → Task 2
- Fehlende Textur oder andere Groß-/Kleinschreibung unter Linux: Datei wird trotzdem gefunden, sonst Warnung und graues Material → Task 3
- Ruckler (langer Frame): Spieler fällt nicht durch den Boden → Task 5
- Diagonal gegen Wand oder in Ecken laufen: gleiten, nicht hängen oder durchrutschen → Task 5
- Leertaste gehalten: Augen bleiben zu und gehen beim Loslassen auf → Task 4

## Dateien

| Pfad | Aufgabe |
|---|---|
| `engine.json`, `src/`, `Content/`, `database/` | Kaiju-Projekt im Repo-Wurzelordner |
| `tools/env.sh`, `tools/build.sh` | Go-Version, Build mit OpenAL |
| `src/rmesh/` | `.rmesh` lesen |
| `src/roomconv/` | Umrechnung, GLB, JSON |
| `src/cmd/roomconv/` | Kommando |
| `src/sim/` | Blinzeln, Ausdauer, Bewegung ohne Engine |
| `src/gameplay/` | Kaiju-Komponenten |
| `tools/build_stage.lua` | Stage `Main` erzeugen |

---

### Task 1: Projektgerüst

**Files:** Create: Kaiju-Projekt, `tools/env.sh`, `tools/build.sh`, `LICENSE`, `CREDITS.txt`, `README.md`, `docs/placeholders.md`

**Interfaces:** Produces: `source tools/env.sh`; `tools/build.sh` → `build/scpcb`; Go-Modul `game`

- [ ] **Step 1:** Branch `etappe-1` anlegen (Worktree).
- [ ] **Step 2:** `kaiju -newproject <leerer Temp-Ordner> -projectname scpcb -enginemode managed`, Ergebnis ins Repo kopieren. Die mitgelieferte `.gitignore` übernehmen. `go.work` ist maschinenlokal, deshalb im README beschreiben, wie Kaiju es neu erzeugt.
- [ ] **Step 3:** `tools/env.sh` stellt `$(cd src && go env GOROOT)/bin` vor `PATH`. `tools/build.sh` führt `go build -tags soloud_openal -o ../build/scpcb .` in `src` aus.
- [ ] **Step 4:** `LICENSE` mit dem offiziellen Text der CC BY-SA 3.0, `CREDITS.txt` als Kopie von `../scpcb/Credits.txt`, README mit Hinweis auf Original, Autoren und Änderungen.
- [ ] **Step 5:** `source tools/env.sh && kaiju validate --project .` → keine Meldung `component.discovery`. `tools/build.sh` → Exitcode 0.
- [ ] **Step 6:** Commit.

### Task 2: `.rmesh` lesen

**Files:** Create: `src/rmesh/rmesh.go`, Test: `src/rmesh/rmesh_test.go`

**Interfaces:** Produces:

```go
func Read(r io.Reader) (*Room, error)
type Room struct {
    Meshes    []Mesh       // sichtbare Flächen
    Collision []HiddenMesh // unsichtbar
    Triggers  []Trigger    // Name + []HiddenMesh
    Entities  Entities
}
type TexRef struct { Kind byte; Name string } // Kind 3 = transparent
type Vertex struct { Pos [3]float32; UV [2][2]float32; Color [3]uint8 }
type Mesh struct { Tex [2]TexRef; Verts []Vertex; Tris [][3]int32 }
type HiddenMesh struct { Verts [][3]float32; Tris [][3]int32 }
type Trigger struct { Name string; Meshes []HiddenMesh }
type Entities struct {
    Lights []Light; Spots []Spot; Sounds []Sound; Waypoints [][3]float32
    Models []Model; Screens []Screen; Starts []Start
}
type Light struct { Pos [3]float32; Range float32; Color [3]uint8; Intensity float32 }
type Spot struct { Light; Pitch, Yaw float32; Inner, Outer int32 }
type Sound struct { Pos [3]float32; ID int32; Range float32 }
type Model struct { File string; Pos, Rot, Scale [3]float32 }
type Screen struct { Pos [3]float32; Image string }
type Start struct { Pos, Rot [3]float32 }
```

Format (little-endian, Strings = int32-Länge + Bytes), Vorlage `LoadRMesh` in `../scpcb/MapSystem.bb:336`: Kopf `RoomMesh` oder `RoomMesh.HasTriggerBox`; Flächen; unsichtbare Kollision; Trigger nur beim zweiten Kopf; Punktobjekte. Danach folgen in den Originaldateien 7 Byte, die ignoriert werden.

- [ ] **Step 1:** Tests mit im Test erzeugten Bytes schreiben:
  - `TestReadMinimal`: ein Dreieck, ein Licht → Werte exakt gleich
  - `TestReadTriggerBox`: Trigger-Name und Dreiecke stimmen
  - `TestReadEmpty`: leere Eingabe → Fehler
  - `TestReadTruncated`: jede abgeschnittene Länge des Minimalraums → Fehler, kein Panic
  - `TestReadHugeCount`: Anzahl `0x7fffffff` → Fehler ohne riesige Speicheranforderung
  - `TestReadOriginals`: liest `$SCPCB_DIR/GFX/map/*.rmesh`, sonst `t.Skip`; 111 Erfolge, nur `room2.rmesh` schlägt fehl; `173_opt.rmesh` hat 24310 Eckpunkte, 12670 Dreiecke, 47 Modelle, 9 Lichter, 3 Trigger
- [ ] **Step 2:** `cd src && go test ./rmesh` → FAIL (`Read` fehlt).
- [ ] **Step 3:** `Read` umsetzen, Fehler mit Byte-Position.
- [ ] **Step 4:** `SCPCB_DIR=<absoluter Pfad> go test ./rmesh -v` → PASS. Commit.

### Task 3: Konverter nach GLB und JSON

**Files:** Create: `src/roomconv/{convert,glb,textures}.go`, `src/cmd/roomconv/main.go`, Test: `src/roomconv/convert_test.go`

**Interfaces:** Consumes: `rmesh.Read`. Produces:

```go
const Scale = 8.0 / 2048.0
func Pos(p [3]float32) [3]float32          // {x*Scale, y*Scale, -z*Scale}
func Tri(t [3]int32) [3]int32              // {t[0], t[2], t[1]}
func FindTexture(dir, name string) (string, bool) // ignoriert Groß-/Kleinschreibung
func Convert(room *rmesh.Room, texDir string) (visual, collision []byte, data RoomData, warnings []string, err error)
```

Kommando: `go run ./cmd/roomconv -src <scpcb> -room 173_opt -out ../Imports` schreibt `173_opt.glb`, `173_opt_col.glb`, `173_opt.json`. Listen in `RoomData` (JSON, Positionen umgerechnet): `lights` (`pos,range,color,intensity`), `sounds` (`pos,id,range`), `waypoints`, `triggers` (`name,min,max`), `models` (`file,pos,yaw`).

Festlegungen: Farbtextur ist `Tex[1]` mit UV-Satz 0, `Tex[0]` (Lightmap) entfällt. Vertexfarben als `COLOR_0`. Ein benannter Knoten pro Fläche (`surf_000_<textur>`). Transparente Flächen: `alphaMode BLEND`, doppelseitig, nicht in der Kollision. Kollision = alle undurchsichtigen Flächen plus `Collision`. Lichtstärke `min(i*0.8, 1)`, Reichweite `range/2000`. Texturen als PNG/JPEG eingebettet. `yaw` bleibt durch die Z-Spiegelung unverändert.

- [ ] **Step 1:** Tests: `TestPos` (`{256,256,256}` → `{1,1,-1}`), `TestTriFlipsWinding`, `TestFindTextureCaseInsensitive` (`Metal3.JPG` findet `metal3.jpg`), `TestMissingTextureWarns` (graues Material, eine Warnung, kein Fehler), `TestAlphaNotInCollision`, `TestLightmapDropped`, `TestGLBHeader` (Magic `glTF`, Länge stimmt).
- [ ] **Step 2:** `go test ./roomconv` → FAIL.
- [ ] **Step 3:** Umsetzen. GLB direkt mit `encoding/json` und `encoding/binary` schreiben, keine neue Abhängigkeit.
- [ ] **Step 4:** `go test ./roomconv` → PASS.
- [ ] **Step 5:** Kommando ausführen, dann beide GLB mit `kaiju eval` über `assets.plan_import` prüfen → keine Fehler. `git -C ../scpcb status --short` → leer. Commit.

### Task 4: Spiellogik ohne Engine

**Files:** Create: `src/sim/{curve,blink,stamina,motion}.go`, Test: `src/sim/sim_test.go`

**Interfaces:** Produces:

```go
const TicksPerSecond = 70
func Ticks(dt float64) float64 // dt*70, begrenzt auf 0..5
func Curve(target, old, smooth, ticks float64) float64 // CurveValue, Main.bb:10598

type Blink struct { Timer, Freq float64; Rand func() float64 }
func NewBlink(rand func() float64) *Blink          // Freq und Timer = 455 + 210*rand()
func (b *Blink) Update(ticks float64, pressed, held bool)
func (b *Blink) Darkness() float64                 // 0 offen .. 1 zu
func (b *Blink) Fraction() float64                 // 0..1 für die Anzeige

type Stamina struct { Value float64 } // Start 100
func (s *Stamina) Update(ticks float64, moving, sprintHeld, crouched bool) (sprinting bool)

type Motion struct { Speed, Crouch, Drop, Shake float64 }
type Input struct { Forward, Right float64; Sprint, Crouched bool }
// yaw in Grad, 0 blickt nach -Z, positiv dreht nach links
func (m *Motion) Update(ticks float64, in Input, yaw float64, sprinting, onGround bool) (delta [3]float64, step bool)
func (m *Motion) EyeOffset() float64 // 0.6 - 0.3*Crouch + sin(Shake)/(20+20*Crouch)*0.6
```

Regeln aus `Main.bb:3048-3076` und `4041-4290`:
- Blinzeln: offen `Timer -= 0.6*ticks`, unter 0 `Timer -= ticks`. Dunkelheit bei `t > -5`: `sin(|t|*18°)`, bei `t > -15`: 1, sonst `|sin(t*18°)|`. Bei `t <= -20` neuer Abstand. Taste gedrückt: `Timer = 0`; gehalten und `Timer < -10`: `Timer = -10`.
- Ausdauer: Erholung `0.15*ticks/1.25` in Bewegung, `*1.25` im Stand, höchstens 100. Sprint nur bei Wert > 0 und nicht geduckt, kostet `0.4*ticks`; fällt der Wert auf ≤ 0, wird er -20.
- Bewegung: Ziel `0.018 * (Sprint 2.5) / (1+Crouch)`, `Speed = Curve(Ziel, Speed, 20)`. Stand: `max(Curve(0, Speed-0.1, 1), 0)`. Diagonal nicht schneller. `Crouch = Curve(0|1, Crouch, 10)`.
- Fallen: in der Luft `Drop = max(Drop-0.006*ticks, -2)`, am Boden 0.
- Schritt: `Shake` wächst um `ticks*min(sprint,1.5)*7` modulo 720; `step`, wenn `Shake mod 360` die 180 überschreitet.

- [ ] **Step 1:** Tests: `TestBlinkInterval` (rand=0 → erster Lidschlag nach 455/0.6/70 s ±1 Takt), `TestBlinkDuration` (geschlossen bis wieder offen: 20 Takte ±1), `TestBlinkHoldAndRelease` (3 s gehalten: Dunkelheit bleibt 1; nach Loslassen nach 10 Takten ±1 offen), `TestSprintDrainsToMinus20`, `TestNoSprintCrouched`, `TestWalkSpeedConverges` (0.018), `TestDiagonalNotFaster`, `TestForwardIsMinusZ`, `TestTicksClamped` (dt=2 → 5), `TestStepCadence` (Gehen: ein Schritt je 360/7 Takte ±1), `TestCurveNoOvershoot`.
- [ ] **Step 2:** `go test ./sim` → FAIL.
- [ ] **Step 3:** Umsetzen. **Step 4:** `go test ./sim` → PASS. Commit.

### Task 5: Spieler mit Kollision

**Files:** Create: `src/gameplay/{mover,player}.go`, Test: `src/gameplay/mover_test.go`. Modify: `src/game_host/input_actions.json`, `src/game.go` (Import von `game/gameplay`)

**Interfaces:** Consumes: `sim`. Produces:

```go
// Kapsel: Radius 0.15, Kugelmitten bei ±0.15 (Gesamthöhe 0.6)
func Move(world box3d.WorldId, pos, delta box3d.Vec3) (newPos box3d.Vec3, onGround bool)
//kaiju:component
type Player struct { MouseSensitivity float32 `default:"0.1"`; PitchLimit float32 `default:"70"` }
func Active(host *engine.Host) *PlayerState // Pitch, Yaw, *sim.Blink, *sim.Stamina
```

`Move` zerlegt den Weg in Teilstücke von höchstens 0,1 Einheiten; je Stück `box3d.WorldCastMover`, danach `WorldCollideMover` mit `SolvePlanes`. Boden = Ebene mit Normale Y > 0,7. Aktionen: `forward`, `back`, `left`, `right`, `sprint` (Shift), `crouch` (Strg, umschaltend), `blink` (Leertaste).

- [ ] **Step 1:** Tests in einer Box3D-Welt aus statischen **Mesh**-Formen: `TestStopsAtWall`, `TestSlidesAlongWall`, `TestCornerNoEscape` (300 Schritte in die Ecke), `TestNoFallThroughOnHitch` (delta Y = -10), `TestOnGround`.
- [ ] **Step 2:** `go test -tags soloud_openal ./gameplay` → FAIL.
- [ ] **Step 3:** `Move`, dann `Player` umsetzen: `Init` meldet sich bei `host.Updater` an, liest `host.Input`, setzt die Primärkamera auf `EyeOffset`, fängt die Maus und gibt sie mit Escape frei.
- [ ] **Step 4:** Tests → PASS. Eingaben mit `kaiju.input.validate` prüfen. Commit.
- [ ] **Step 5:** Falls Mesh-Kollision hier scheitert: anhalten und mit dem Nutzer über Boxen sprechen.

### Task 6: Stage mit Raum, Licht und Platzhaltern

**Files:** Create: `tools/build_stage.lua`, Stage `Main`, importierte Assets unter `Content/`. Modify: `docs/placeholders.md`

**Interfaces:** Consumes: Dateien aus Task 3, Komponente `Player`. Produces: Stage `Main` mit `Room`, `RoomCollision`, `Light_00`–`Light_08`, `Prop_<nr>_<datei>`, `SCP173_Placeholder`, `Player`.

- [ ] **Step 1:** Beide GLB mit `assets.plan_import` und `assets.import` (`--allow-save`) importieren.
- [ ] **Step 2:** Lua-Skript: `assets.place_model` für den Raum; `rigidbody` mit `Shape=5` (Mesh), `BodyType=0` für die Kollision, unsichtbar; 9 Punktlichter aus dem JSON; 47 graue Würfel (Kante 0,3) ohne Kollision; SCP-173 als schlichte graue Kapsel ohne Gesicht oder Details; Spieler am ersten Wegpunkt. Vorhandene Stage wird ersetzt, damit das Skript wiederholbar ist.
- [ ] **Step 3:** `kaiju render --project . --stage Main --out <tmp>/raum.png`, Bild ansehen: Texturen richtig herum, nicht gespiegelt (Schrift auf `label173.jpg` lesbar), Wände von innen sichtbar.
- [ ] **Step 4:** Lichtstärke und Nebel (Original: 0,5 bis 6,0) abstimmen, bis der Raum düster, aber lesbar ist. Bild dem Nutzer zeigen.
- [ ] **Step 5:** `kaiju validate --project .` → `valid: true`. Platzhalterliste füllen: 47 Modelle, SCP-173. Commit.

### Task 7: Blinzelanzeige und Ton

**Files:** Create: `src/gameplay/{hud,footsteps}.go`, Test: `src/gameplay/footsteps_test.go`. Modify: `tools/build_stage.lua`

**Interfaces:** Consumes: `Active(host)`, `step` aus `sim.Motion`. Produces: Komponenten `BlinkHUD`, `Footsteps`; `func StepClip(metal, run bool, n int) string`

- [ ] **Step 1:** Test `TestStepClip`: `(false,false,0)` → `Step1.ogg`, `(true,true,7)` → `RunMetal8.ogg`.
- [ ] **Step 2:** Schritt-OGGs aus `SFX/Step` importieren. Metall gilt bei `metal3.jpg`, `dirtymetal.jpg`, `metalpanels.jpg`, `metalpanels2.jpg`: Strahl nach unten, Fläche über den Dreiecksindex bestimmen. Geduckt Lautstärke 0,4.
- [ ] **Step 3:** `BlinkHUD`: schwarze Vollbildfläche mit Deckkraft `Darkness()`, Balken mit `Fraction()`.
- [ ] **Step 4:** Umgebungston: `sound` an der Position aus dem JSON, `Loop=true`, `Radius` = Reichweite. Datei `ambience<ID>` aus `Data/rooms.ini`; vorher an `MapSystem.bb:1698` prüfen, ob die ID bei 0 oder 1 beginnt.
- [ ] **Step 5:** Tests → PASS. Im gestarteten Spiel `game.audio` prüfen: Stimme aktiv, Backend ist OpenAL. Commit.

### Task 8: Abnahme

- [ ] **Step 1:** `go test -tags soloud_openal ./...` → PASS; `kaiju validate --project .` → `valid: true`.
- [ ] **Step 2:** `tools/build.sh`, danach Release-Paket mit `kaiju build --project . --release`. Prüfen, ob es OpenAL enthält; sonst das Paket mit dem Binary aus `tools/build.sh` versehen und das im README festhalten.
- [ ] **Step 3:** Automatische Probe im instrumentierten Spiel: 5 s vorwärts laufen, Bild und Position prüfen (im Raum, nicht gefallen).
- [ ] **Step 4:** Komponentenwert (`MouseSensitivity`) ändern, speichern, neu öffnen, Wirkung prüfen, zurücksetzen.
- [ ] **Step 5:** `git -C ../scpcb status --short` → leer. Commit. Spieltest durch den Nutzer anhand der 7 Ziele im Entwurf.
