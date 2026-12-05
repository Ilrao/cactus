#!/usr/bin/env bash
# Pruebas de la interfaz de cactushell con QtTest, sin Quickshell ni
# Wayland: los QML reales con los simuladores de shell/preview/mocks (los
# mismos de la vista previa). Simulan el mouse y el teclado y revisan el
# resultado (por ejemplo, arrastrar módulos en Ajustes → Barra).
#
# Uso: shell/preview/test.sh   (corre shell/preview/tests/tst_*.qml)
#
# Necesita qmltestrunner y el módulo QML QtTest de Qt 6. En Arch:
# qt6-declarative. En Debian/Ubuntu: qml6-module-qttest.
set -euo pipefail

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
repo=$(cd "$here/../.." && pwd)
# shellcheck source=shell/preview/lib.sh
source "$here/lib.sh"

runner=$(command -v qmltestrunner6 || command -v qmltestrunner || true)
[[ -z $runner && -x /usr/lib/qt6/bin/qmltestrunner ]] && runner=/usr/lib/qt6/bin/qmltestrunner
[[ -n $runner ]] || { echo "falta qmltestrunner de Qt 6" >&2; exit 2; }

work=$(mktemp -d)
chmod 700 "$work"
trap 'rm -rf "$work"' EXIT

preview_modules "$work"
cfg="$work/config"
mkdir -p "$cfg/cactus"
printf 'style = "m3-expressive"\npalette = "cactus-noche"\n' > "$cfg/cactus/theme.toml"
echo '{}' > "$cfg/cactus/shell.json"
preview_mocks "$work" "$cfg" m3-expressive ""

LANG=es_AR.UTF-8 QT_QPA_PLATFORM=offscreen QT_QUICK_BACKEND=software \
  QML_XHR_ALLOW_FILE_READ=1 XDG_RUNTIME_DIR="$work" \
  "$runner" -import "$work/mocks" -import "$work" -input "$here/tests" 2>&1 | grep -v 'propagateSizeHints'
exit "${PIPESTATUS[0]}"
