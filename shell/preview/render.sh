#!/usr/bin/env bash
# Vista previa de cactushell sin Quickshell ni Wayland.
#
# Renderiza los QML reales de la barra y el dock con Qt 6 en modo sin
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

# Único cambio a los QML: el anclaje a los bordes de la pantalla es de
# Wayland (layer-shell) y no existe fuera de Quickshell.
awk '/^    anchors \{$/{skip=1; next} skip && /^    \}$/{skip=0; next} !skip' \
  "$work/qs/bar/Bar.qml" > "$work/Bar.qml" && mv "$work/Bar.qml" "$work/qs/bar/Bar.qml"
sed -i '/^    anchors.bottom: true$/d' "$work/qs/dock/Dock.qml"

mkdir -p "$out"
for pair in m3-expressive:cactus-noche pixel-art:cactus-pixel; do
  style=${pair%%:*} palette=${pair#*:}
  cfg="$work/config-$style"
  mkdir -p "$cfg/cactus"
  printf 'style = "%s"\npalette = "%s"\n' "$style" "$palette" > "$cfg/cactus/theme.toml"
  cat > "$cfg/cactus/shell.json" <<'JSON'
{"pinned":[{"id":"com.mitchellh.ghostty","name":"Ghostty"},{"id":"zen","name":"Zen Browser"},{"id":"org.gnome.Nautilus","name":"Archivos"},{"id":"code-oss","name":"Code - OSS"}],"tuna":["cactus","tuna"],"launcher":["fuzzel"]}
JSON

  rm -rf "$work/mocks"
  cp -r "$here/mocks" "$work/mocks"
  sed -i "s|@CONFIG@|$cfg|; s|@ICONS@|$here/icons|" "$work/mocks/Quickshell/QuickshellGlobal.qml"
  sed "s|@OUT@|$out/cactushell-$style.png|; s|@FONTS@|$fonts|g" "$here/Scene.qml.in" > "$work/scene.qml"

  LANG=es_AR.UTF-8 QT_SCALE_FACTOR=2 QT_QPA_PLATFORM=offscreen QT_QUICK_BACKEND=software \
    QML_XHR_ALLOW_FILE_READ=1 XDG_RUNTIME_DIR="$work" \
    timeout 60 "$qml" -I "$work/mocks" -I "$work" "$work/scene.qml" 2>&1 | grep -v propagateSizeHints || true
  [[ -s $out/cactushell-$style.png ]] || { echo "no se generó la captura de $style" >&2; exit 1; }
  echo "$out/cactushell-$style.png"
done
