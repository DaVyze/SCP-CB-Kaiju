# Platzhalter

Alles hier ist vorläufig und wird später ersetzt.

| Objekt in der Stage | Steht für | Geplant |
|---|---|---|
| `SCP173` / `Figur` | SCP-173, verhält sich schon richtig, sieht aber noch aus wie eine Kapsel | eigenes Design, siehe Lizenzfrage im Entwurf |

Das Warnschild vor der Kammer (`label173.jpg`) zeigt statt des Fotos ein
geschwärztes Feld, weil die Rechte an der Skulptur ungeklärt sind.
`tools/censor_label.sh` erzeugt es, der Raumkonverter nimmt alles aus
`Imports/replacements` anstelle der Originale. Auch aus den älteren Git-Commits ist
das Foto entfernt.

Einrichtung: Alle Möbel, Kisten und Lampen kommen aus dem Original. Gegen
Schränke, Kisten und Stühle läuft man, der Rest hat keine Kollision.

Licht: Die Hängelampen sind im Original dunkel, das Licht kommt dort aus flachen
Leuchten in der Decke. Hier leuchten die Lampen selbst. Die zwei roten Lichter in
der Kammer von SCP-173 haben wie im Original keine sichtbare Quelle.

Türen: Modell, Maße, Bewegung und Töne kommen aus dem Original. Abweichungen:

| Tür | Im Original | Hier |
|---|---|---|
| `Door_Steg` | offen und verschlossen | geschlossen, mit Knopf bedienbar |
| `Door_Treppe` | ohne Knöpfe, geht per Ereignis auf | geschlossen, mit Knopf bedienbar |
| `Door_Schleuse_Sued` | innen kein Knopf, wer zu langsam ist, sitzt fest | ein Knopf innen an der Wand |
| `Sackgasse_Tor` | geht mit Zugangskarte 6 auf, die es kaum gibt | steht fest |
| `Door_Schleuse_West_…` | verschlossen, dahinter liegt nichts | ebenso |
| `Door_Aufzug_Kabine` | steht offen, ein Ereignis schließt sie | steht offen, der Aufzug fährt nicht |
| `Door_Gasschleuse_Innen_…` | offen, schließen sich beim Betreten | stehen offen |
| Schwere Tür zur Kammer (15.6, 1.5, -6.6) | steht offen | fehlt noch |

Zugangskarten: Türen und Stufen wie im Original (`card` in `tools/rooms.json`). Die Karte
muss nur in den Taschen sein, im Original nimmt man sie in die Hand. SCP-173 öffnet solche
Türen nicht. `TestCardsSolveMaps` prüft an 300 Seeds, dass man immer gewinnen kann. Hebel bedient man wie Knöpfe mit einem Druck.

Musik: `Menu`, `Intro` und `Credits` kommen aus dem Original. Dort beginnt das
Intro erst mit dem Ereignis der Wachen, hier sofort. Bereichs- und
Verfolgungsmusik folgt mit den Bereichen und Gegnern.

Codeschlösser fehlen noch.

Gegenstände: `tools/extract_items.py` holt Orte und Namen aus dem Original,
`tools/convert_items.sh` die Bilder. Karten, Papier und Augentropfen sind flache Kästen mit
Bild statt der Originalmodelle. Fotos in elf Akten sind geschwärzt, weil ihre Rechte ungeklärt
sind. Ganz fehlt das Blatt „Leaflet“, es zeigt ein echtes verletztes Kind. Zwei Notizen
in `Bueros_Leitung` liegen vor statt hinter der verschlossenen Tür. Was noch keine Wirkung hätte,
fehlt: Gasmaske, Verbandskasten, Weste, Batterien, Nachtsicht, Funkgerät.

Räume südlich des Lagers: Das Tesla-Tor ist aus, in der Gasschleuse kommt kein
Gas und eine Tür ist nie zufällig kaputt. Die Monitore rauschen und
flackern, zeigen aber feste Bilder statt einer Kamera. Im Türraum leuchtet nur eine der drei roten Lampen des Originals,
dafür ohne Schimmer durch die Wand.

Karte: „Neues Spiel“ würfelt die Räume hinter der Südtür nach einem Seed zusammen.
Die Stage `Main` zeigt im Editor eine feste Anordnung mit allen Räumen. Der Generator
ist ein eigener, Seeds aus dem Original ergeben andere Karten.

Spielstand: Gespeichert werden Seed, Spieler, Taschen, Gegenstände, Türen, Aufzüge, SCP-914 und
SCP-173 (`game.Menu`, `save.go`). Ändert sich der Kartengenerator, passt ein alter Stand nicht
mehr, dann beginnt derselbe Seed mit einem Hinweis von vorn.

Einleitung (Stage `Intro`, `game.Intro`, Plan in `tools/intro.json`): Zelle, Weg mit den Wachen,
Kammer und Ausbruch wie im Original, mit dessen Figuren, Bewegungen und Stimmen. Danach geht es
an derselben Stelle in der Zufallskarte weiter, die zwei Toten liegen dort noch (`game.Aftermath`).
Wer wegläuft, wird verfolgt und nach zwei Warnungen erschossen, außer im Explorer-Modus.
Einfacher als im Original: Die Wachen folgen einer festen Strecke (`game.Figure`), im Zellentrakt
sind außer ihnen kaum Leute unterwegs, und der tote Wächter auf dem Balkon fehlt danach. Es spricht
immer nur einer: Auf dem Weg kommt nur, was vor der Tür noch zu Ende geht (`talk.go`), im Original
redet die Wache dazwischen. Eine Tür
der Zellen (`door02`) und die Gesichter der Figuren stammen aus den Texturen des Originals.

SCP-173 ohne Einleitung: Hier fällt kurz das Licht aus, sobald man Vorraum und ersten Flur verlässt. Hinter Fensterscheiben gilt
es als nicht gesehen. Im Explorer-Modus läuft es herum, tötet aber nicht.
Im Angsthasen-Modus fehlen es und der Stromausfall ganz.

Räume hinter der Südtür: In der Schleuse fehlen die zwei Kameras mit
Monitoren und der Dampf, im Lager die Kamera, die Gasmaske und die Batterien.

Labortrakt (südlich der `Infostelle`): Die SCPs selbst fehlen.

| Raum | Im Original | Hier |
|---|---|---|
| `SCP914` | veredelt alle Gegenstände, macht aus Akten andere und selten eine Universalkarte | veredelt Karten und Augentropfen. Fine macht aus Karte 1 und 2 sicher die nächste, damit jede Karte lösbar ist |
| `SCP970` | endloser Flur, der mit jeder Runde schlimmer wird | endloser Flur, bleibt immer gleich |
| `SCP012` | ein Hebel lässt den Kasten herunter, die Partitur zwingt den Spieler | Kasten ist unten, keine Wirkung |
| `SCP205` | Schatten auf der Leinwand | nur Scheinwerfer |
| `SCP372`, `SCP1123`, `SCP1162` | Ereignisse | leer, das Obergeschoss von SCP-1123 ist nicht erreichbar |
| `Lager939` | Keller mit drei SCP-939 | Aufzüge und Keller gehen, keine Gegner |
| `Quarantaene_Eingang` | erst nach einem Ereignis offen | normale Tür |
| `Leitstand` | ein Monitor zeigt eine Kamera | feste Bilder |

Das Schild von SCP-1123 fehlt im Original als Datei, `tools/censor_label.sh`
erzeugt ein eigenes. Die Überwachungskameras schwenken, zeichnen aber nichts auf.

Zone 3 (südlich von `Kontrollpunkt_2`): Büros, noch ohne SCPs.

| Raum | Im Original | Hier |
|---|---|---|
| `SCP079` | Computer spricht | Computer ist aus |
| `SCP860` | Waldtür führt mit SCP-860 in den Wald, Gang daneben ist zu | Waldtür ist zu, der Gang daneben geht auf |
| `Tor_A_Oberflaeche`, `Ausgang` oben | Tag, Wachen, Hubschrauber, mehrere Enden | Nacht mit Mond, Flutern und zwei Suchscheinwerfern, niemand da. Wer hinauskommt, hat gewonnen (`game.Exit`) |
| `Aufzuege` | außer Betrieb | wie im Original |
| `Bueros_Aktenlager`, `Bueros_Leitung` | Codeschlösser | gehen ohne Code |
| `Buero_Strom` | Hebel schalten Licht und Türen | Hebel sind fest |
| `Tesla_Buero`, `Buero_Gasschleuse` | Tesla-Tor, Gas | aus, wie in Zone 1 |
| `Cafeteria` | SCP-294 gibt Getränke aus | Automat ist Deko |
| `Krankenstation`, `Toiletten` | Ereignisse | leer |

Zwei Wandbilder zeigen im Original Fotos echter Menschen mit unklaren Rechten.
`tools/make_portraits.sh` zeichnet dafür Umrisse.

Zone 2 (südlich von `Kontrollpunkt_1`): Auch hier fehlen die SCPs.

| Raum | Im Original | Hier |
|---|---|---|
| `Tunnel_…`, `Kreuzung_…` | teils ganz ohne Licht | Hängelampen, damit man den Weg findet |
| `Tesla_HCZ` | Tesla-Tor | aus, wie in Zone 1 |
| `SCP008` | Deckel mit der Kurbel schließen | Deckel steht offen, die Schleuse geht |
| `SCP035` | Codeschloss, Gas, SCP spricht | der erste Hebel öffnet die Schleuse, der zweite ist fest |
| `SCP049` | Strom und Generator an, dann fährt der Aufzug | Aufzüge fahren immer, Hebel sind fest |
| `SCP106` | Magnet und Köder | Halle, Treppen und Leitstand sind begehbar, Hebel sind fest |
| `SCP895` | Kamerabild treibt in den Wahnsinn | Monitor zeigt "OFFLINE" |
| `SCP513`, `SCP966`, `Pruefraum` | Ereignisse | leer |
| `Server`, `Sprengkopf` | Hebel schalten Strom und Sprengkopf | Hebel sind fest |
| `Wartungsschleuse` | Aufzüge führen in ein zufälliges Tunnelnetz | Aufzüge fahren nicht, Tor geht ohne Code |
| `Lagerschacht` | Leiche mit Ausrüstung | leer |

Noch nicht gebaut sind Orte, zu denen erst Ereignisse oder Gegenstände führen:
Taschendimension von SCP-106, Welt von SCP-1499, Wald
von SCP-860 und die Wartungstunnel.
