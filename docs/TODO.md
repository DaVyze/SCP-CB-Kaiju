# TODO

## Überwachungsmonitore beleben

- [x] Alle Monitore: Rauschen, wandernder Balken, blinkendes „REC“ oder „OFFLINE“, seltene
      Bildstörungen (`room_screen_…` im Material Studio). Beim Stromausfall gehen sie mit aus
      (`game.Monitor`).
- [ ] Danach vielleicht einzelne Monitore mit echtem Kamerabild, zum Beispiel im `Leitstand`.
      Jedes Bild zeichnet einen Raum zusätzlich, also klein, mit wenigen Bildern je Sekunde
      und nur, solange man hinsieht.

## Indirektes Licht ohne Raytracing

Versuch vom 26.12.2026 mit Kaijus `IndirectLighting` (Screen-Space, `RenderView.SetIndirectLighting`):
ungeeignet. Es reicht nur wenige Dezimeter weit, Radius 3 und 6 ergeben dasselbe Bild. Mit
`Bounce` 4 wird das Bild höchstens 1,5 % heller, ab 20 leuchten Kanten und Streifen auf.
`Strength` ändert bei unserem fast schwarzen Himmel nichts Sichtbares.

- [ ] Licht je Raum vorberechnen. Das passt zur Zufallskarte, weil jeder Raum seine Lampen mitbringt.
      Es muss mit den Lampen dimmen (`ZoneLights`, Stromausfall) und das heutige Streulicht
      (`bounce`) ersetzen, damit es dunkel bleibt.

## Stromausfall

- [ ] Die Glühbirnen der Hängelampen bleiben hell, obwohl ihr Licht aus ist.

## Figuren

- [ ] SCP-173: eine eigene Statue statt der Kapsel.
- [ ] Easter Egg: Beim Seed „baka senpai“ (`00BA-KASE-NPA1`) steht statt der Statue ein Mädchen im
      Anime-Stil in der Kammer. Es verhält sich genau wie SCP-173 und wechselt ungesehen zwischen
      fünf oder sechs festen Posen. Wartet auf das Modell.
- [ ] Neue Modelle für die Testsubjekte. Erst eines, dann die übrigen.

## Engine

- [ ] Der Mischer (`soloud`, `calcActiveVoices_internal`) stürzt ab, wenn einmalige Raumklänge alle
      16 Stimmen belegen und noch ein Klang dazukommt. `play3D` in `sounds.go` begrenzt sie deshalb
      auf 12. Den Fehler bei Kaiju melden.

## Beobachten

- [ ] Ein Testbild des Zellentrakts war einmal fleckig und spiegelnd, drei Wiederholungen waren
      normal. Vermutlich waren Texturen noch nicht geladen.
