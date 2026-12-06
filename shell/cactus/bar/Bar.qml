import QtQuick
import Quickshell
import qs.theme
import qs.common

// La barra: tres zonas (izquierda, centro y derecha) con los módulos que
// se eligen en Ajustes → Barra. Arriba o abajo; en píldoras sueltas o con
// fondo de lado a lado; fija o escondida hasta llevar el mouse al borde.
PanelWindow {
    id: bar

    required property var modelData
    screen: modelData

    readonly property bool atBottom: BarCatalog.position === "bottom"
    readonly property bool solid: BarCatalog.style === "solid"
    readonly property bool autohide: BarCatalog.autohide

    anchors {
        top: !bar.atBottom
        bottom: bar.atBottom
        left: true
        right: true
    }
    implicitHeight: BarCatalog.height
    exclusiveZone: bar.autohide ? 0 : implicitHeight
    color: "transparent"

    // Escondida: aparece con el mouse encima y se va un rato después.
    property bool peek: false

    Timer {
        id: leave
        interval: 600
        onTriggered: bar.peek = false
    }

    Reveal {
        id: reveal
        item: bar.contentItem
        open: !bar.autohide || bar.peek
        distance: bar.atBottom ? bar.implicitHeight : -bar.implicitHeight
    }

    // Escondida, solo el borde recibe el mouse: lo demás pasa a las ventanas.
    mask: Region {
        item: hit
    }

    Item {
        id: hit
        width: parent.width
        height: reveal.open ? parent.height : 6
        y: bar.atBottom ? parent.height - height : 0
    }

    Item {
        anchors.fill: parent

        HoverHandler {
            onHoveredChanged: {
                if (hovered) {
                    leave.stop();
                    bar.peek = true;
                } else {
                    leave.restart();
                }
            }
        }
    }

    BarContent {
        id: content

        width: parent.width
        height: parent.height
        barWindow: bar
        screen: bar.modelData
        opacity: reveal.opacity
        transform: Translate {
            y: reveal.shift
        }
    }
}
