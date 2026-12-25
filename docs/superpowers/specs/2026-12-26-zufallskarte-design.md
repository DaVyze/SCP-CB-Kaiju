# Zufallskarte, Seed und Entwicklerschalter – Entwurf

Status: Weg A freigegeben am 2026-12-26, Seite „Neues Spiel" nach Rückmeldung ergänzt

## Absicht

Jedes neue Spiel soll eine andere Karte haben. Wer einen Fehler meldet, nennt
den Seed, und die Karte lässt sich genau so wieder aufbauen. Danach folgt
SCP-173 mit eigenem Entwurf. Damit sich Licht und Räume dann noch in Ruhe prüfen lassen,
gibt es vorher den Schalter „Do not hurt me".

## Verhalten

- „Neues Spiel" würfelt eine Karte. Vorraum und erster Flur sind immer gleich.
- Zonen nacheinander: Labore, Wartungstunnel, Büros mit beiden Ausgängen,
  dazwischen die Kontrollpunkte.
- Jeder besondere Raum kommt genau einmal vor. Gewöhnliche Flure, Ecken und Kreuzungen
  füllen die Karte und dürfen fehlen oder mehrfach vorkommen.
- Jeder Raum ist erreichbar, kein Raum schneidet einen anderen, auch im Keller nicht.
- „Neues Spiel" öffnet eine eigene Seite mit Platz für weitere Optionen. Der Seed ist
  dort schon gewürfelt, man kann ihn ändern oder neu würfeln.
- Der Seed besteht aus 12 Zeichen Crockford Base32 (60 Bit, so viel wie 15 Zeichen Hex),
  angezeigt als `K7M2-9QXD-4T1B`. Kleinbuchstaben, Striche und Leerzeichen sind erlaubt,
  O gilt als 0, I und L als 1. Kürzere Eingaben werden vorn mit Nullen gefüllt.
- Pausenmenü: zeigt den Seed. Auf der festen Karte steht dort nichts.
- Dieselbe Seite hat den Schalter „Explorer" (Do not hurt me), in allen Versionen. Er gilt
  für das neue Spiel, die letzte Wahl wird gespeichert. Der Spieler kann nicht sterben und
  SCPs beachten ihn nicht.

## Nicht dabei

- Gleiche Karten wie das Original bei gleichem Seed
- Speichern, Gegenstände, neue Räume
- SCP-173, also hat der Schalter noch keine spürbare Wirkung

## Darf nicht passieren

- Ein Seed, der hängen bleibt oder eine Karte mit unerreichbaren Räumen ergibt
- Derselbe Seed ergibt unter Linux, Windows und im Browser verschiedene Karten
- Räume lassen sich nicht mehr einzeln im Editor bearbeiten

## Ansätze

- **A, gewählt: beim Spielstart umräumen.** `Main.stage` bleibt die Vorlage. Vor
  dem Laden bekommen die Räume neue Plätze und Drehungen, Flure werden kopiert oder
  weggelassen.
- **B: fertige Karten mitliefern.** Weniger Risiko, aber kein echter Seed.
- **C: eine Datei je Raum.** Größter Umbau, der Editor zeigt keine ganze Karte.

## Befunde

- 107 Räume, alle im 8-Meter-Raster. 31 ragen über ihr Feld hinaus, am weitesten
  `Ausgang`, `Tor_A_Oberflaeche`, `Lager939` und `SCP049` (Keller).
- 118 Türen stehen auf Feldgrenzen, 142 innerhalb von Räumen.
- Türen, Aufzüge und Lichtbereiche hängen nicht am Raum, sondern liegen einzeln in der Stage.
- `stages.Deserialize` liefert die ganze Beschreibung vor dem Laden. Entwickler-Builds
  lesen JSON (`DataBinding`), Release-Builds fertige Komponenten (`RawDataBinding`).
- Kinder drehen und bewegen sich im Spiel mit ihrem Raum mit.

## Meine Festlegungen

- Startet das Spiel direkt mit der Stage `Main` (Editor, Tests), bleibt die feste Karte.
- Beide Außengelände liegen weit abseits, man erreicht sie nur per Aufzug.
- Die Zahl der Räume bleibt ähnlich wie heute, etwa 90 bis 120.
- Passt ein Versuch nicht, würfelt der Generator mit demselben Seed weiter. Er
  meldet nach 200 Versuchen einen Fehler, dann startet die feste Karte.
