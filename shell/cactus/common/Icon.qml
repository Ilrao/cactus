import QtQuick
import qs.theme

// Ícono de Material Symbols por nombre (su ligadura), por ejemplo
// "volume_up". En Pixel Art va relleno siempre; en Material, filled lo
// rellena con el eje FILL de la tipografía variable (Qt 6.7 o más nuevo).
Text {
    id: root

    property string name
    property int size: 20
    property bool filled: false
    readonly property bool fill: filled || Theme.pixel

    text: name
    color: Theme.c.text
    font.family: Theme.fontIcon
    font.pixelSize: size
    width: size
    height: size
    horizontalAlignment: Text.AlignHCenter
    verticalAlignment: Text.AlignVCenter

    function applyAxes() {
        if (root.font.variableAxes === undefined)
            return;
        root.font.variableAxes = {
            "FILL": root.fill ? 1 : 0,
            "opsz": Math.max(20, Math.min(48, root.size))
        };
    }

    onFillChanged: applyAxes()
    onSizeChanged: applyAxes()
    Component.onCompleted: applyAxes()
}
