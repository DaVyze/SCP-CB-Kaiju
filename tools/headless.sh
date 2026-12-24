#!/bin/sh
# Führt einen Befehl in einem unsichtbaren Weston aus (Headless-Backend mit
# GL-Renderer und eigenem Xwayland). Das Spiel rendert weiter über Vulkan auf
# der GPU, aber kein Fenster erscheint, und Maus und Tastatur des Desktops
# erreichen es nicht. Kaiju öffnet sein Fenster über X11; Xvfb scheidet aus,
# weil es kein DRI3 bietet und radv die Oberfläche dort ablehnt.
#
# Der Vulkan-Validation-Layer der Debug-Builds kostet viel Zeit und ist hier
# abgeschaltet. KAIJU_VALIDATION=1 lässt ihn an.
# Aufruf: tools/headless.sh ./build/game
# Voraussetzung: weston (ab 12) mit Xwayland-Modul.
set -u
if ! command -v weston >/dev/null 2>&1; then
    echo "headless: weston fehlt" >&2
    exit 98
fi
dir=$(mktemp -d)
log="$dir/weston.log"
sock="wl-kaiju-$$"
weston --backend=headless --renderer=gl --xwayland --socket="$sock" \
    --width=1920 --height=1080 --idle-time=0 --log="$log" >/dev/null 2>&1 &
wpid=$!
cleanup() {
    kill "$wpid" 2>/dev/null
    wait "$wpid" 2>/dev/null
    rm -rf "$dir"
}
trap cleanup EXIT INT TERM
disp=""
for _ in $(seq 1 100); do
    disp=$(grep -o 'xserver listening on display :[0-9]*' "$log" 2>/dev/null | grep -o ':[0-9]*' | head -1)
    [ -n "$disp" ] && break
    kill -0 "$wpid" 2>/dev/null || break
    sleep 0.1
done
if [ -z "$disp" ]; then
    echo "headless: weston/Xwayland startet nicht" >&2
    cat "$log" >&2
    exit 99
fi
if [ "${KAIJU_VALIDATION:-0}" != 1 ]; then
    VK_LOADER_LAYERS_DISABLE=VK_LAYER_KHRONOS_validation
    export VK_LOADER_LAYERS_DISABLE
fi
# Ton: Das Spiel gibt über OpenAL Soft aus. Headless bleibt es
# stumm (Treiber "null"), damit Tests nicht über die Lautsprecher des
# Desktops spielt; der Weg bis zum OpenAL-Gerät läuft trotzdem.
# ALSOFT_DRIVERS=pipewire (o. ä.) vor dem Aufruf macht ihn hörbar.
DISPLAY="$disp" WAYLAND_DISPLAY="$sock" KAIJU_HEADLESS=1 ALSOFT_DRIVERS="${ALSOFT_DRIVERS:-null}" "$@"
