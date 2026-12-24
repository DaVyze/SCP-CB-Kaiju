# SCP – Containment Breach, Kaiju-Port

Portierung von [SCP – Containment Breach](https://github.com/Regalis11/scpcb)
(Blitz3D) auf die [Kaiju Engine](https://github.com/KaijuEngine/kaiju).
Stand: Etappe 1, ein begehbarer Raum.

## Bauen

Benötigt werden Go, der Befehl `kaiju`, Vulkan und OpenAL.

    source tools/env.sh
    kaiju validate --project .
    tools/build.sh

`go.work` gehört zum jeweiligen Rechner und liegt nicht im Repo. Fehlt die
Datei, das Projekt einmal mit `kaiju -openproject .` öffnen.

## Lizenz und Herkunft

Das Original stammt von Joonas Rikkonen („Regalis“) und vielen weiteren
Mitwirkenden, siehe [CREDITS.txt](CREDITS.txt). Es basiert auf Werken der
SCP Foundation (http://www.scp-wiki.net/).

Original und Port stehen unter
[CC BY-SA 3.0](http://creativecommons.org/licenses/by-sa/3.0/), siehe
[LICENSE](LICENSE).

Änderungen gegenüber dem Original: Der Code ist in Go neu geschrieben, Räume
sind nach GLB konvertiert, Lightmaps durch Echtzeitlicht ersetzt. Fehlende
Teile stehen in [docs/placeholders.md](docs/placeholders.md).
