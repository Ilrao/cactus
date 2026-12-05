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
    implicitHeight: bar.solid ? 56 : 64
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

    Item {
        id: content

        width: parent.width
        height: parent.height
        opacity: reveal.opacity
        transform: Translate {
            y: reveal.shift
        }

        // Estilo "barra entera": un fondo de lado a lado.
        Rectangle {
            visible: bar.solid
            anchors.fill: parent
            color: Theme.c.surface

            Rectangle {
                width: parent.width
                height: Theme.pixel ? Theme.border : 1
                y: bar.atBottom ? 0 : parent.height - height
                color: Theme.pixel ? Theme.c.outline : Theme.c.surfaceHighest
            }
        }

        BarZone {
            id: leftZone
            zone: "left"
            barWindow: bar
            screen: bar.modelData
            flat: bar.solid
            anchors.left: parent.left
            anchors.leftMargin: 16
            anchors.verticalCenter: parent.verticalCenter
        }

        // En el medio de la pantalla; si no entra ahí (muchos módulos a un
        // lado), se corre para quedar entre las otras dos zonas.
        BarZone {
            zone: "center"
            barWindow: bar
            screen: bar.modelData
            flat: bar.solid
            anchors.verticalCenter: parent.verticalCenter
            x: {
                const ideal = (parent.width - width) / 2;
                const min = leftZone.x + leftZone.width + 12;
                const max = rightZone.x - 12 - width;
                return Math.round(Math.max(min, Math.min(ideal, max)));
            }
        }

        BarZone {
            id: rightZone
            zone: "right"
            barWindow: bar
            screen: bar.modelData
            flat: bar.solid
            anchors.right: parent.right
            anchors.rightMargin: 16
            anchors.verticalCenter: parent.verticalCenter
        }
    }
}
