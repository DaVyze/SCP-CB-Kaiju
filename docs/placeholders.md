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
| `Gate_Sackgasse` | geht mit Zugangskarte 6 auf | steht fest |
| `Door_Schleuse_West_…` | verschlossen, dahinter liegt nichts | ebenso |
| `Door_Aufzug_Kabine` | steht offen, ein Ereignis schließt sie | steht offen, der Aufzug fährt nicht |
| `Door_Gasschleuse_Innen_…` | offen, schließen sich beim Betreten | stehen offen |
| Schwere Tür zur Kammer (15.6, 1.5, -6.6) | steht offen | fehlt noch |

Im Labortrakt gehen alle Türen ohne Zugangskarte auf, auch die, die im Original
eine brauchen. Hebel bedient man wie Knöpfe mit einem Druck.

Musik: `Menu`, `Intro` und `Credits` kommen aus dem Original. Dort beginnt das
Intro erst mit dem Ereignis der Wachen, hier sofort. Bereichs- und
Verfolgungsmusik folgt mit den Bereichen und Gegnern.

Zugangskarten und Codeschlösser fehlen noch.

Räume südlich des Lagers: Das Tesla-Tor ist aus, in der Gasschleuse kommt kein
Gas und eine Tür ist nie zufällig kaputt. Die Monitore rauschen und
flackern, zeigen aber feste Bilder statt einer Kamera. Im Türraum leuchtet nur eine der drei roten Lampen des Originals,
dafür ohne Schimmer durch die Wand.

Karte: „Neues Spiel“ würfelt die Räume hinter der Südtür nach einem Seed zusammen.
Die Stage `Main` zeigt im Editor eine feste Anordnung mit allen Räumen. Der Generator
ist ein eigener, Seeds aus dem Original ergeben andere Karten.

SCP-173: Im Original brechen Ereignisse mit Wachen den Frieden. Hier fällt kurz das
Licht aus, sobald man Vorraum und ersten Flur verlässt. Hinter Fensterscheiben gilt
es als nicht gesehen. Im Explorer-Modus läuft es herum, tötet aber nicht.
Im Angsthasen-Modus fehlen es und der Stromausfall ganz.

Räume hinter der Südtür: In der Schleuse fehlen die zwei Kameras mit
Monitoren und der Dampf, im Lager die Kamera und die Gegenstände (Gasmaske,
Batterien, Zugangskarte, Dokumente).

Labortrakt (südlich der `Infostelle`): Die SCPs selbst und alle Gegenstände fehlen.

| Raum | Im Original | Hier |
|---|---|---|
| `SCP914` | veredelt Gegenstände | steht still, Tor und Raum sind begehbar |
| `SCP970` | endloser Flur, der mit jeder Runde schlimmer wird | endloser Flur, bleibt immer gleich |
| `SCP012` | ein Hebel lässt den Kasten herunter, die Partitur zwingt den Spieler | Kasten ist unten, keine Wirkung |
| `SCP205` | Schatten auf der Leinwand | nur Scheinwerfer |
| `SCP372`, `SCP1123`, `SCP1162` | Ereignisse | leer, das Obergeschoss von SCP-1123 ist nicht erreichbar |
| `Lager939` | Keller mit drei SCP-939 | Aufzüge und Keller gehen, keine Gegner |
| `Quarantaene_Eingang` | erst nach einem Ereignis offen | normale Tür |
| `Leitstand` | ein Monitor zeigt eine Kamera | feste Bilder |

Das Schild von SCP-1123 fehlt im Original als Datei, `tools/censor_label.sh`
erzeugt ein eigenes. Die Überwachungskameras schwenken, zeichnen aber nichts auf.

Zone 3 (südlich von `Kontrollpunkt_2`): Büros, noch ohne SCPs und Gegenstände.

| Raum | Im Original | Hier |
|---|---|---|
| `SCP079` | Computer spricht, Tore mit Karte | Computer ist aus, Tore gehen ohne Karte |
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

Zone 2 (südlich von `Kontrollpunkt_1`): Auch hier fehlen SCPs und Gegenstände.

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
| `Kontrollpunkt_2` | führt in Zone 3 mit besserer Karte | geht ohne Karte |

Noch nicht gebaut sind Orte, zu denen erst Ereignisse oder Gegenstände führen:
Einleitung (`173bright`), Taschendimension von SCP-106, Welt von SCP-1499, Wald
von SCP-860 und die Wartungstunnel.
