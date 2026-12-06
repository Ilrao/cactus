import QtQuick
import qs.theme
import qs.common

// El notch de la barra: el centro (o, en "Notch único", toda la barra)
// dentro de la forma oscura pegada al borde de arriba. Lo usan la barra y
// la ventana que despliega los paneles (NotchWindow), así se ven iguales.
Item {
    id: root

    property var barWindow
    property var screen
    // "center", o las tres zonas en "Notch único".
    property var zones: ["center"]
    // Ocupado por un panel desplegado: el mouse no lo expande.
    property bool hoverEnabled: true

    readonly property bool hovered: hover.hovered
    readonly property bool expanded: BarCatalog.expand && root.hoverEnabled && hover.hovered && NotchState.panel === ""
    readonly property int pad: Theme.hard ? 16 : 22

    implicitWidth: row.implicitWidth + root.pad * 2 + shape.flare * 2
    implicitHeight: BarCatalog.height

    NotchShape {
        id: shape
        flipped: BarCatalog.position === "bottom"
        anchors.fill: parent
    }

    HoverHandler {
        id: hover
    }

    Row {
        id: row
        anchors.centerIn: parent
        spacing: 16

        Repeater {
            model: root.zones

            delegate: BarZone {
                required property string modelData
                anchors.verticalCenter: parent ? parent.verticalCenter : undefined
                zone: modelData
                barWindow: root.barWindow
                screen: root.screen
                host: root
                flat: true
            }
        }
    }
}
