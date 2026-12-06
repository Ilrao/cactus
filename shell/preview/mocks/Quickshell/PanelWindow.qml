import QtQuick
// Simulación: en Quickshell es una ventana de layer-shell; acá, un Item.
Item {
    property var screen
    property int exclusiveZone
    property int exclusionMode
    property bool focusable
    property color color: "transparent"
    property var mask
    readonly property Item contentItem: this
}
