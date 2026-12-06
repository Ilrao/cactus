#!/usr/bin/env bash
# Vista previa de cactushell sin Quickshell ni Wayland.
#
# Renderiza los QML reales de la barra, el dock, el launcher (también
# buscando paquetes), las notificaciones, el bloqueo y el panel de control con Qt 6 en modo sin
# pantalla, con las partes de Quickshell reemplazadas por simulaciones
# (mocks/) que traen datos de ejemplo: 4 escritorios, 3 ventanas abiertas,
# volumen al 42 % y batería al 82 %. Los íconos son genéricos.
#
# Uso: shell/preview/render.sh [carpeta de salida]   (por defecto docs/capturas)
#
# Necesita el runtime de QML de Qt 6 con QtQuick y el plugin de SVG.
# En Arch: qt6-declarative qt6-svg. En Debian/Ubuntu: qml-qt6
# qml6-module-qtquick qml6-module-qtquick-window qt6-svg-plugins.
set -euo pipefail

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
repo=$(cd "$here/../.." && pwd)
out=$(realpath -m "${1:-$repo/docs/capturas}")

# shellcheck source=shell/preview/lib.sh
source "$here/lib.sh"
qml=$(preview_qml)
[[ -n $qml ]] || { echo "falta el runtime de QML de Qt 6 (qml)" >&2; exit 1; }

# Tipografías: se bajan una vez a una caché del repo (ignorada por git).
fonts="$here/.cache/fonts"
mkdir -p "$fonts"
get() { [[ -s $fonts/$2 ]] || curl -fsSL -o "$fonts/$2" "$1"; }
get "https://raw.githubusercontent.com/google/fonts/main/ofl/robotoflex/RobotoFlex%5BGRAD%2Copsz%2Cslnt%2Cwdth%2Cwght%5D.ttf" RobotoFlex.ttf
get "https://raw.githubusercontent.com/google/fonts/main/ofl/vt323/VT323-Regular.ttf" VT323-Regular.ttf
get "https://raw.githubusercontent.com/google/fonts/main/ofl/pressstart2p/PressStart2P-Regular.ttf" PressStart2P-Regular.ttf
get "https://raw.githubusercontent.com/google/fonts/main/ofl/spacegrotesk/SpaceGrotesk%5Bwght%5D.ttf" SpaceGrotesk.ttf
get "https://raw.githubusercontent.com/google/fonts/main/ofl/inter/Inter%5Bopsz%2Cwght%5D.ttf" Inter.ttf
get "https://raw.githubusercontent.com/google/fonts/main/ofl/archivoblack/ArchivoBlack-Regular.ttf" ArchivoBlack-Regular.ttf
get "https://raw.githubusercontent.com/google/material-design-icons/master/variablefont/MaterialSymbolsRounded%5BFILL%2CGRAD%2Copsz%2Cwght%5D.ttf" MaterialSymbolsRounded.ttf
get "https://raw.githubusercontent.com/google/material-design-icons/master/variablefont/MaterialSymbolsSharp%5BFILL%2CGRAD%2Copsz%2Cwght%5D.ttf" MaterialSymbolsSharp.ttf

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

preview_modules "$work"

mkdir -p "$out"
# STYLES="bento neo-brutalism" renderiza solo esos estilos.
for pair in m3-expressive:cactus-noche pixel-art:cactus-pixel bento:cactus-noche neo-brutalism:papel; do
  style=${pair%%:*} palette=${pair#*:}
  [[ -n ${STYLES:-} && " $STYLES " != *" $style "* ]] && continue
  cfg="$work/config-$style"
  mkdir -p "$cfg/cactus"
  printf 'style = "%s"\npalette = "%s"\n' "$style" "$palette" > "$cfg/cactus/theme.toml"
  cat > "$cfg/cactus/shell.json" <<'JSON'
{"pinned":[{"id":"com.mitchellh.ghostty","name":"Ghostty"},{"id":"zen","name":"Zen Browser"},{"id":"org.gnome.Nautilus","name":"Archivos"},{"id":"code-oss","name":"Code - OSS"}],"cactus":"cactus","tuna":["cactus","tuna"],"tunaChat":["cactus","tuna","chat"],"tunaVoice":["cactus","tuna","voice"]}
JSON

  # escena|notificaciones de ejemplo|estado inicial (JS)
  while IFS='|' read -r name notifs setup; do
    # ONLY="launcher|packages" renderiza solo esas escenas.
    [[ -n ${ONLY:-} && ! $name =~ ^(${ONLY})$ ]] && continue
    preview_mocks "$work" "$cfg" "$style" "$notifs"
    png="$out/cactushell-$style.png"
    [[ -n $name ]] && png="$out/cactushell-$name-$style.png"
    sed "s|@OUT@|$png|; s|@FONTS@|$fonts|g; s|@SETUP@|$setup|" "$here/Scene.qml.in" > "$work/scene.qml"

    LANG=es_AR.UTF-8 QT_SCALE_FACTOR=2 QT_QPA_PLATFORM=offscreen QT_QUICK_BACKEND=software \
      QML_XHR_ALLOW_FILE_READ=1 XDG_RUNTIME_DIR="$work" \
      timeout 60 "$qml" -I "$work/mocks" -I "$work" "$work/scene.qml" 2>&1 | grep -v propagateSizeHints || true
    [[ -s $png ]] || { echo "no se generó $png" >&2; exit 1; }
    echo "$png"
  done <<'VARIANTS'
||
launcher||LauncherState.mode = "all"; LauncherState.query = "android"; LauncherState.open = true;
launcher-tuna||LauncherState.mode = "tuna"; LauncherState.query = "instalá obs y dejalo en el dock"; LauncherState.open = true; TunaAsk.ask("instalá obs y dejalo en el dock");
packages||LauncherState.mode = "packages"; LauncherState.query = "zen browser"; LauncherState.open = true;
packages-auth||LauncherState.mode = "packages"; LauncherState.query = "zen browser"; LauncherState.open = true; Packages.job = "zen-browser-bin"; Packages.phase = "running"; Quickshell.previewPolkit = "ask";
packages-progress||LauncherState.mode = "packages"; LauncherState.query = "zen browser"; LauncherState.open = true; Packages.job = "zen-browser-bin"; Packages.phase = "running"; Packages.percent = 46; Packages.label = "Bajando zen-browser-bin"; Packages.log = ["$ paru -S --needed --noconfirm zen-browser-bin", "==> Compilando zen-browser-bin", "==> Terminó de compilar zen-browser-bin", "resolviendo dependencias...", "Paquetes (1) zen-browser-bin-1.2.1-1", "(1/1) instalando zen-browser-bin"];
packages-done||LauncherState.mode = "packages"; LauncherState.query = "zen browser"; LauncherState.open = true; Packages.job = "zen-browser-bin"; Packages.phase = "done"; Packages.percent = 100; Packages.log = ["$ paru -S --needed --noconfirm zen-browser-bin", "==> Terminó de compilar zen-browser-bin", "Paquetes (1) zen-browser-bin-1.2.1-1", "(1/1) instalando zen-browser-bin", ":: Ejecutando hooks posteriores a la transacción...", "zen-browser-bin se instaló correctamente"];
notifications|1|
notifications-center|1|NotchState.open("notifications", null);
notch-control||NotchState.open("control", null);
notch-calendar||NotchState.open("calendar", null);
notch-media||NotchState.open("media", null);
notch-network||NotchState.open("network", null);
notch-bluetooth||NotchState.open("bluetooth", null);
notch-volume||NotchState.open("volume", null);
notch-system||NotchState.open("system", null);
bar-island||Config.bar = { mode: "island" };
tuna-listening||TunaState.listening(); TunaState.heard = "poné algo tranquilo y bajá el brillo"; Qt.createQmlObject("import QtQuick; import qs.tuna; Timer { interval: 100; repeat: true; running: true; onTriggered: TunaState.level = 0.8 }", root);
tuna-thinking||TunaState.listening(); TunaState.heard = "instalá obs y dejalo en el dock"; TunaState.setPhase("thinking"); TunaState.tool = "instalando obs-studio con pacman";
tuna-answer||TunaState.answer("Listo: instalé obs-studio y lo dejé en el dock. Antes guardé un punto de restauración, por si querés volver atrás.", 1);
notch-install||Packages.job = "obs-studio"; Packages.phase = "running"; Packages.percent = 64; Packages.label = "Bajando obs-studio";
notch-music||notchWin.mediaFlash = true;
bar-island-bottom||Config.bar = { mode: "island", position: "bottom" }; NotchState.open("calendar", null);
bar-island-bottom-music||Config.bar = { mode: "island", position: "bottom" }; notchWin.mediaFlash = true;
bar-bottom-panel||Config.bar = { position: "bottom" }; NotchState.open("calendar", null, 1000);
osd-volume||OsdState.ready = true; OsdState.show("volume", 45, "45%");
osd-brightness||OsdState.ready = true; OsdState.show("brightness", 80, "80%");
osd-layout||OsdState.ready = true; OsdState.show("layout", 0, "Teclado: Inglés (US)");
lock|1|root.lockPreview = true; LockState.input = "cactus26";
panel-display||PanelState.show("display");
panel-display-monitor||PanelState.show("display"); root.later = () => { const p = root.findPage(); p.contentY = Math.max(0, p.contentHeight - p.height); };
panel-display-confirm||PanelState.show("display"); Qt.callLater(() => { const p = root.findPage(); p.selected = "DP-1"; p.revert = { name: "DP-1", key: "mode", value: "2560x1440@143.998" }; p.countdown = 12; });
panel-sound||PanelState.show("sound");
panel-network||PanelState.show("network");
panel-bluetooth||PanelState.show("bluetooth");
panel-power||PanelState.show("power");
panel-fans||PanelState.show("fans");
panel-rgb||PanelState.show("rgb");
panel-themes||PanelState.show("themes");
panel-themes-preview||PanelState.show("themes"); root.later = () => { const p = root.findPage(); p.loading = true; p.paletteId = "desierto"; };
panel-themes-apply||PanelState.show("themes"); root.later = () => { const p = root.findPage(); p.contentY = p.contentHeight - p.height; };
panel-themes-light||PanelState.show("themes"); root.later = () => { const p = root.findPage(); p.loading = true; p.paletteId = "cactus-dia"; };
panel-wallpapers||PanelState.showWallpapers();
panel-dock||PanelState.show("dock");
panel-language||PanelState.show("language");
panel-language-en||Config.language = "en"; PanelState.show("language");
notch-control-ja||Config.language = "ja"; NotchState.open("control", null);
panel-search||PanelState.show("display"); root.later = () => { panel.startSearch("fon"); };
dock-large||Config.dockSize = "large";
panel-bar||PanelState.show("bar");
power||PowerState.show(); PowerState.selected = 1;
polkit||Quickshell.previewPolkit = "ask";
greeter||root.greeterPreview = true; GreeterState.users = [{ name: "ana", display: "Ana" }, { name: "rao", display: "Rao" }]; GreeterState.userIndex = 0; GreeterState.input = "cactus";
greeter-error||root.greeterPreview = true; GreeterState.users = [{ name: "ana", display: "Ana" }]; GreeterState.input = "mal"; GreeterState.submit();
polkit-error||Quickshell.previewPolkit = "wrong";
power-confirm||PowerState.show(); PowerState.choose(4);
panel-bar-modules||PanelState.show("bar"); root.later = () => { const p = root.findPage(); p.selected = "network"; p.contentY = 900; };
panel-bar-styles||PanelState.show("bar"); root.later = () => { const p = root.findPage(); p.styleTab = "workspaces"; p.contentY = p.contentHeight - p.height; };
bar-modules||Config.bar = { layout: { left: [["launcher"], ["workspaces"], ["media"]], center: [["clock"]], right: [["system"], ["bluetooth", "microphone", "network", "volume", "battery"], ["settings", "power"], ["tuna"]] }, options: { clock: { seconds: true }, workspaces: { numbers: true }, media: { artist: false }, bluetooth: { name: false }, network: { name: false } } };
bar-solid||Config.bar = { style: "solid", layout: { left: [["workspaces"], ["media"]], center: [["clock"]], right: [["tray", "network", "volume", "battery", "notifications"], ["tuna"]] } };
bar-small||Config.bar = { height: 40, layout: { left: [["launcher"], ["workspaces"], ["media"]], center: [["clock"]], right: [["network", "volume", "battery"], ["tuna"]] } };
bar-tall||Config.bar = { height: 80, layout: { left: [["launcher"], ["workspaces"], ["media"]], center: [["clock"]], right: [["network", "volume", "battery"], ["tuna"]] } };
capture||CaptureState.show("photo"); CaptureState.screenName = "DP-1"; CaptureState.select("DP-1", Qt.rect(240, 150, 680, 460));
capture-record||CaptureState.show("video"); CaptureState.screenName = "DP-1"; CaptureState.select("DP-1", Qt.rect(240, 150, 680, 460));
capture-recording||CaptureState.kind = "video"; CaptureState.recordRect = Qt.rect(240, 150, 680, 460); CaptureState.recordLabel = "680 × 460"; CaptureState.startedAt = Date.now() - 42000; CaptureState.recording = true; Config.bar = { layout: { left: [["launcher"], ["workspaces"]], center: [["clock"]], right: [["network", "volume", "battery"], ["capture", "power"]] } };
capture-result||CaptureState.setResult({ kind: "photo", file: "/root/Imágenes/Capturas/captura-2026-12-06-12-04-31.png", saved: true, copied: true, width: 680, height: 460, bytes: 217088 });
capture-result-video||CaptureState.setResult({ kind: "video", file: "/root/Videos/Grabaciones/grabacion-2026-12-06-12-05-48.mp4", saved: true, copied: true, bytes: 14680064, seconds: 72 });
panel-capture||PanelState.show("capture");
lock-error|1|root.lockPreview = true; LockState.message = "Contraseña incorrecta."; LockState.messageIsError = true;
VARIANTS
done
