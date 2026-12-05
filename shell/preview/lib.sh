# Lo que comparten la vista previa (render.sh) y las pruebas de la interfaz
# (test.sh): armar los módulos qs.* con los QML reales y los simuladores de
# Quickshell. Se carga con "source"; necesita $here (shell/preview) y $repo.

# preview_qml busca el runtime de QML de Qt 6.
preview_qml() {
  local qml
  qml=$(command -v qml6 || command -v qml || true)
  for c in /usr/lib/qt6/bin/qml /usr/lib/qt6/bin/qml6; do
    [[ -z $qml && -x $c ]] && qml=$c
  done
  echo "$qml"
}

# preview_modules WORK: copia shell/cactus a WORK/qs con sus qmldir. Único
# cambio a los QML: el anclaje a los bordes de la pantalla y las propiedades
# de capa son de Wayland (layer-shell) y no existen fuera de Quickshell.
preview_modules() {
  local work=$1 dir name f type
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
  for f in "$work"/qs/*/*.qml; do
    awk '/^    (anchors|margins) \{$/{skip=1; next} skip && /^    \}$/{skip=0; next} !skip' "$f" > "$f.tmp" && mv "$f.tmp" "$f"
    sed -i '/^    anchors\.\(top\|bottom\|left\|right\): true$/d; /^    WlrLayershell\./d' "$f"
  done
}

# preview_mocks WORK CONFIG STYLE NOTIFS: los simuladores de Quickshell en
# WORK/mocks, con la carpeta de configuración, el estilo (para los datos de
# ejemplo) y si hay notificaciones de ejemplo ("1" o "").
preview_mocks() {
  local work=$1 cfg=$2 style=$3 notifs=$4
  rm -rf "$work/mocks"
  cp -r "$here/mocks" "$work/mocks"
  sed -i "s|@CONFIG@|$cfg|; s|@ICONS@|$here/icons|; s|@NOTIFS@|$notifs|" "$work/mocks/Quickshell/QuickshellGlobal.qml"
  sed -i "s|@ICONS@|$here/icons|g" "$work/mocks/Quickshell/Services/SystemTray/SystemTray.qml"
  sed -i "s|@DATA@|$here/data|g; s|@STYLE@|$style|g" "$work/mocks/Quickshell/Io/Process.qml"
  sed -i "s|@DATA@|$here/data|g" "$work/mocks/Quickshell/Services/Mpris/Mpris.qml"
}
