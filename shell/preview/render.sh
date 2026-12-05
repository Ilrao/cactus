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

qml=$(command -v qml6 || command -v qml || true)
for c in /usr/lib/qt6/bin/qml /usr/lib/qt6/bin/qml6; do
  [[ -z $qml && -x $c ]] && qml=$c
done
[[ -n $qml ]] || { echo "falta el runtime de QML de Qt 6 (qml)" >&2; exit 1; }

# Tipografías: se bajan una vez a una caché del repo (ignorada por git).
fonts="$here/.cache/fonts"
mkdir -p "$fonts"
get() { [[ -s $fonts/$2 ]] || curl -fsSL -o "$fonts/$2" "$1"; }
get "https://raw.githubusercontent.com/google/fonts/main/ofl/robotoflex/RobotoFlex%5BGRAD%2Copsz%2Cslnt%2Cwdth%2Cwght%5D.ttf" RobotoFlex.ttf
get "https://raw.githubusercontent.com/google/fonts/main/ofl/vt323/VT323-Regular.ttf" VT323-Regular.ttf
get "https://raw.githubusercontent.com/google/fonts/main/ofl/pressstart2p/PressStart2P-Regular.ttf" PressStart2P-Regular.ttf
get "https://raw.githubusercontent.com/google/material-design-icons/master/variablefont/MaterialSymbolsRounded%5BFILL%2CGRAD%2Copsz%2Cwght%5D.ttf" MaterialSymbolsRounded.ttf
get "https://raw.githubusercontent.com/google/material-design-icons/master/variablefont/MaterialSymbolsSharp%5BFILL%2CGRAD%2Copsz%2Cwght%5D.ttf" MaterialSymbolsSharp.ttf

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# Módulos qs.* con los QML reales de cactushell y sus qmldir.
mkdir -p "$work/qs"
for dir in "$repo"/shell/cactus/*/; do
  name=$(basename "$dir")
  cp -r "$dir" "$work/qs/$name"
  {
    echo "module qs.$name"
    for f in "$work/qs/$name"/*.qml; do
      type=$(basename "$f" .qml)
      if grep -q '^pragma Singleton' "$f"; then echo "singleton $type 1.0 $type.qml"; else echo "$type 1.0 $type.qml"; fi
    done
  } > "$work/qs/$name/qmldir"
done

# Único cambio a los QML: el anclaje a los bordes de la pantalla y las
# propiedades de capa son de Wayland (layer-shell) y no existen fuera de
# Quickshell.
for f in "$work"/qs/*/*.qml; do
  awk '/^    (anchors|margins) \{$/{skip=1; next} skip && /^    \}$/{skip=0; next} !skip' "$f" > "$f.tmp" && mv "$f.tmp" "$f"
  sed -i '/^    anchors\.\(top\|bottom\|left\|right\): true$/d; /^    WlrLayershell\./d' "$f"
done

mkdir -p "$out"
for pair in m3-expressive:cactus-noche pixel-art:cactus-pixel; do
  style=${pair%%:*} palette=${pair#*:}
  cfg="$work/config-$style"
  mkdir -p "$cfg/cactus"
  printf 'style = "%s"\npalette = "%s"\n' "$style" "$palette" > "$cfg/cactus/theme.toml"
  cat > "$cfg/cactus/shell.json" <<'JSON'
{"pinned":[{"id":"com.mitchellh.ghostty","name":"Ghostty"},{"id":"zen","name":"Zen Browser"},{"id":"org.gnome.Nautilus","name":"Archivos"},{"id":"code-oss","name":"Code - OSS"}],"cactus":"cactus","tuna":["cactus","tuna"],"tunaChat":["cactus","tuna","chat"],"tunaVoice":["cactus","tuna","voice"],"pkgInstall":["cactus","pkg","install"]}
JSON

  # escena|notificaciones de ejemplo|estado inicial (JS)
  while IFS='|' read -r name notifs setup; do
    rm -rf "$work/mocks"
    cp -r "$here/mocks" "$work/mocks"
    sed -i "s|@CONFIG@|$cfg|; s|@ICONS@|$here/icons|; s|@NOTIFS@|$notifs|" "$work/mocks/Quickshell/QuickshellGlobal.qml"
    sed -i "s|@ICONS@|$here/icons|g" "$work/mocks/Quickshell/Services/SystemTray/SystemTray.qml"
    sed -i "s|@DATA@|$here/data|g; s|@STYLE@|$style|g" "$work/mocks/Quickshell/Io/Process.qml"
    sed -i "s|@DATA@|$here/data|g" "$work/mocks/Quickshell/Services/Mpris/Mpris.qml"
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
packages||LauncherState.mode = "packages"; LauncherState.query = "zen browser"; LauncherState.open = true;
notifications|1|
notifications-center|1|Notifs.centerOpen = true;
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
panel-themes-preview||PanelState.show("themes"); root.later = () => { const p = root.findPage(); p.paletteId = "desierto"; };
panel-themes-light||PanelState.show("themes"); root.later = () => { const p = root.findPage(); p.paletteId = "cactus-dia"; };
panel-wallpapers||PanelState.showWallpapers();
panel-dock||PanelState.show("dock");
panel-search||PanelState.show("display"); root.later = () => { panel.startSearch("fon"); };
dock-large||Config.dockSize = "large";
panel-bar||PanelState.show("bar");
power||PowerState.show(); PowerState.selected = 1;
power-confirm||PowerState.show(); PowerState.choose(4);
panel-barmodules||PanelState.show("barmodules"); root.later = () => { const p = root.findPage(); p.selected = "network"; };
bar-modules||Config.bar = { layout: { left: [["launcher"], ["workspaces"], ["media"]], center: [["clock"]], right: [["system"], ["bluetooth", "microphone", "network", "volume", "battery"], ["settings", "power"], ["tuna"]] }, options: { clock: { seconds: true }, workspaces: { numbers: true }, media: { artist: false }, bluetooth: { name: false }, network: { name: false } } };
bar-solid||Config.bar = { style: "solid", layout: { left: [["workspaces"], ["media"]], center: [["clock"]], right: [["tray", "network", "volume", "battery", "notifications"], ["tuna"]] } };
bar-small||Config.bar = { height: 40, layout: { left: [["launcher"], ["workspaces"], ["media"]], center: [["clock"]], right: [["network", "volume", "battery"], ["tuna"]] } };
bar-tall||Config.bar = { height: 80, layout: { left: [["launcher"], ["workspaces"], ["media"]], center: [["clock"]], right: [["network", "volume", "battery"], ["tuna"]] } };
lock-error|1|root.lockPreview = true; LockState.message = "Contraseña incorrecta."; LockState.messageIsError = true;
VARIANTS
done
