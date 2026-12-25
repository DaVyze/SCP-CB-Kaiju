# Platzhalter

Alles hier ist vorläufig und wird später ersetzt.

| Objekt in der Stage | Steht für | Geplant |
|---|---|---|
| `SCP173_Placeholder` | SCP-173, schlichte Kapsel ohne KI | eigenes Design, siehe Lizenzfrage im Entwurf |

Das Warnschild vor der Kammer (`label173.jpg`) zeigt statt des Fotos ein
geschwärztes Feld, weil die Rechte an der Skulptur ungeklärt sind.
`tools/censor_label.sh` erzeugt es, der Raumkonverter nimmt alles aus
`Imports/replacements` anstelle der Originale. Das Foto steckt noch in älteren
Git-Commits. Vor einer Veröffentlichung muss es auch dort heraus.

Einrichtung: Alle Möbel, Kisten und Lampen kommen aus dem Original. Gegen
Schränke, Kisten und Stühle läuft man, der Rest hat keine Kollision.

Türen: Modell, Maße, Bewegung und Töne kommen aus dem Original. Abweichungen:

| Tür | Im Original | Hier |
|---|---|---|
| `Door_Steg` | offen und verschlossen | geschlossen, mit Knopf bedienbar |
| `Door_Treppe` | ohne Knöpfe, geht per Ereignis auf | geschlossen, mit Knopf bedienbar |
| `Door_Weiter` | führt in den nächsten Raum | verschlossen, bis es ihn gibt |
| `Door_Schleuse_Sued` | innen kein Knopf, wer zu langsam ist, sitzt fest | ein Knopf innen an der Wand |
| `Gate_Sackgasse` | geht mit Zugangskarte 6 auf | steht fest |
| Schwere Tür zur Kammer (15.6, 1.5, -6.6) | steht offen | fehlt noch |

Musik: `Menu`, `Intro` und `Credits` kommen aus dem Original. Dort beginnt das
Intro erst mit dem Ereignis der Wachen, hier sofort. Bereichs- und
Verfolgungsmusik folgt mit den Bereichen und Gegnern.

Zugangskarten und Codeschlösser fehlen noch.

Räume hinter der Südtür: Im Original würfelt ein Kartengenerator sie zusammen,
hier ist die Anordnung fest. In der Schleuse fehlen die zwei Kameras mit
Monitoren und der Dampf, im Lager die Kamera und die Gegenstände (Gasmaske,
Batterien, Zugangskarte, Dokumente).
