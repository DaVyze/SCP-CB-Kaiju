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

Einrichtungsmodelle, je ein grauer Würfel ohne Kollision (`Prop_<Nummer>_<Name>`):

| Originaldatei | Anzahl |
|---|---|
| boxfile_a.x | 3 |
| boxfile_b.x | 1 |
| cabinet_a.x | 1 |
| cabinet_b.x | 2 |
| keyboard.x | 13 |
| lamp1.x | 1 |
| lamp2.x | 8 |
| monitor.x | 10 |
| officeseat_a.x | 8 |

Türen: Modell, Maße, Bewegung und Töne kommen aus dem Original. Abweichungen:

| Tür | Im Original | Hier |
|---|---|---|
| `Door_Steg` | offen und verschlossen | geschlossen, mit Knopf bedienbar |
| `Door_Treppe` | ohne Knöpfe, geht per Ereignis auf | geschlossen, mit Knopf bedienbar |
| `Door_Sued` | führt in den nächsten Raum | verschlossen, bis es ihn gibt |
| Schwere Tür zur Kammer (15.6, 1.5, -6.6) | steht offen | fehlt noch |

Musik: `Menu`, `Intro` und `Credits` kommen aus dem Original. Dort beginnt das
Intro erst mit dem Ereignis der Wachen, hier sofort. Bereichs- und
Verfolgungsmusik folgt mit den Bereichen und Gegnern.

Zugangskarten, Codeschlösser und Türen, die von selbst zufallen, fehlen noch.
