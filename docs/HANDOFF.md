# Handoff

Stand: 28.12.2026. Für alle, die ohne den bisherigen Chatverlauf weitermachen.

## Worum es geht

Portierung von SCP – Containment Breach (Blitz3D, CC BY-SA 3.0) auf Kaiju. Keine 1:1-Kopie,
kleine Verbesserungen sind erwünscht. Dunkle Stimmung und harte Schatten sind am wichtigsten.
Erst die Karte, dann das Gameplay. Aufbau, Steuerung, Tests und Raumbau stehen im `README_de.adoc`,
Regeln für Assets und Komponenten in `AGENTS.md`, offene Aufgaben in `TODO.md`.

## Was fertig ist

- Startmenü, Pause, Optionen, Speichern, Credits, Deutsch und Englisch.
- Einleitung mit Wachen, SCP-173 und Stromausfall, Todesseite.
- Zufallskarte mit Seed, Türen, Karten, Aufzüge, SCP-914, Gegenstände.
- Builds für Linux, Windows und Browser über GitHub.

## Zuletzt behoben

- Der Kartenleser am Tor der `Sackgasse` sitzt jetzt an der Wand rechts neben dem Tor und
  schaut in den Raum, der Fluter hängt bündig unter dem Sturz. `TestDeadEndMounts` prüft
  beides an Seed `8Z6C-YADW-FAN7`, `tools/playtest_card_reader.lua` im Spiel.
- Nach dem Ausbruch wechselt das Spiel auch dann zu `Main`, wenn man in der Kammer bleibt.
  `game.Breach` trennt das Licht von der Verfolgung. Beim Blick vom Steg oder der Treppe
  zur Nordtür fliehen zwei Angestellte vor SCP-173. Erst hinter dem ersten Flur beginnt
  die freie Verfolgung. Test mit `tools/playtest_office.lua`, Aufruf im Dateikopf.
- Die Innenseite der Hängelampen in `Intro` nutzt `room_lamp_reflector` aus Material Studio.
  `raySettings` schaltet Reflexionen für glatte Flächen auf allen drei RT-Stufen ein.
  Mit `lighting.RayDebugReflections` lässt sich ihr Beitrag getrennt prüfen.

- **Absturz mit Raytracing** beim Verlassen der Zelle (`failed to wait for frame slot`, `-4`).
  Fehler in Kaiju 26.12.27.1: Wächst die Lampenliste zweimal, kann der neue Puffer dieselbe Kennung
  haben wie ein gelöschter. Kaiju schreibt die Verknüpfung dann nicht neu, und die Grafikkarte liest
  aus freigegebenem Speicher. `tools/engine_fix.sh` ergänzt beim Bauen die fehlende Zeile, das
  installierte Kaiju bleibt unverändert.
- **VSync** ohne Wirkung: Die neue Engine verwarf unsere Einstellung. Jetzt über `SetPresentMode`.
- **Streifen an den Wänden** ohne Raytracing: Lampen werfen dort keine Schatten mehr.

## Offen

- [ ] Den Fehler mit der Lampenliste bei Kaiju melden (`motionUpload` in
      `rendering/rigid_motion_vulkan.go`). Bei jedem Update prüfen, ob `engine_fix.sh` noch nötig ist.
- [ ] Gate A: mit Raytracing dunkle Flecken rechts, ohne sind mehr Lampen zugleich sichtbar.
- [ ] Browser-Version seit Kaiju 26.12.27.1 nicht getestet.
- [ ] 112 Raummaterialien haben keinen Graphen für das Material Studio. Als Ausnahme in
      `tools/validate.py` erlaubt. Die Zustimmung nach `AGENTS.md` liegt nur für die Verwendung
      von `room_figure_scientist` an `Flucht_1` und `Flucht_2` vor. Die Skelettanimation
      dieser beiden Figuren braucht Kaijus `pbr_skinned`-Material.
- [ ] Etwa 60 Stellen mit deckungsgleichen Flächen in den Originalräumen.
- [ ] Licht vorberechnen: erst Kaijus neues GI abwarten und testen.
- [ ] Später: Tasten belegen, Kantenglättung, Texturen Stück für Stück durch bessere ersetzen
      (verlustfrei, keine JPEGs).

## Stolperfallen

- Immer `source tools/env.sh` und `tools/build.sh`. `kaiju build` allein baut ohne OpenAL **und ohne
  die Korrektur** oben, stürzt mit Raytracing also wieder ab. Dasselbe gilt für das Starten aus dem Editor.
- Nach jedem Kaiju-Update die Einleitung **mit und ohne** Raytracing spielen, in Echtzeit und mit
  Umsehen vor der Zelle. Nur mit fester Schrittweite fällt so ein Absturz nicht auf.
- Ein Absturz der Grafikkarte setzt sie zurück, der ganze PC hängt kurz. Solche Tests vorher
  absprechen. Ein einzelner guter Lauf beweist nichts, mindestens drei machen.
- Builds ändern `database/project.json`: danach `git restore database/project.json`.
- `kaiju test` bricht nach 30 s ab. Lange Prüfungen haben deshalb Teile (`--params`).
- `kaiju version` öffnet den Editor.
- Raytracing wechselt erst nach einem Neustart des Spiels.
- Go-Tests brauchen `SCPCB_DIR` und mehrere Minuten, `./gameplay` am besten aufgeteilt.

## Git

- Entwickelt wird auf `dev`, Veröffentlichungen kommen von `main`. Mergen und pushen macht der Besitzer.
- Commit-Messages auf Englisch.
