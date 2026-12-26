# TODO

## Überwachungsmonitore beleben

Die Bilder auf den Monitoren sind feste Texturen (`room_screen_…`, `room_screen_offline`).

- [ ] Alle Monitore: Rauschen, wandernde Zeilen, blinkendes „REC“ und seltene Bildstörungen.
      Beim Stromausfall gehen sie mit aus.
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

## Beobachten

- [ ] Ein Testbild des Zellentrakts war einmal fleckig und spiegelnd, drei Wiederholungen waren
      normal. Vermutlich waren Texturen noch nicht geladen.
