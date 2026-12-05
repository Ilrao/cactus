import QtQuick
import qs.theme

// Deslizador de 0 a 1. Material 3 Expressive: barra gruesa con una perilla
// vertical que corta la pista. Pixel Art: bloques.
Item {
    id: root

    property real value: 0
    property bool enabled: true
    // Mientras se arrastra se muestra lo que marca el mouse, no el valor real.
    property real shown: area.pressed ? dragValue : value
    property real dragValue: 0
    signal moved(real value)

    implicitWidth: 300
    implicitHeight: 32
    opacity: enabled ? 1 : 0.4

    readonly property int blocks: 20

    // Material
    Item {
        visible: !Theme.pixel
        anchors.fill: parent

        Rectangle {
            anchors.verticalCenter: parent.verticalCenter
            width: Math.max(8, root.shown * (parent.width - 10))
            height: 16
            radius: 8
            color: Theme.c.accent
        }

        Rectangle {
            id: thumb
            anchors.verticalCenter: parent.verticalCenter
            x: Math.max(8, root.shown * (parent.width - 10)) + 3
            width: 4
            height: 32
            radius: 2
            color: Theme.c.accent
        }

        Rectangle {
            anchors.verticalCenter: parent.verticalCenter
            x: thumb.x + 7
            width: Math.max(0, parent.width - x)
            height: 16
            radius: 8
            color: Theme.c.surfaceHighest
        }
    }

    // Pixel Art
    Row {
        visible: Theme.pixel
        anchors.verticalCenter: parent.verticalCenter
        spacing: 2

        Repeater {
            model: root.blocks

            Rectangle {
                required property int index
                width: (root.width - (root.blocks - 1) * 2) / root.blocks
                height: 18
                color: index < Math.round(root.shown * root.blocks) ? Theme.c.accent : Theme.c.surfaceHighest
            }
        }
    }

    MouseArea {
        id: area

        anchors.fill: parent
        anchors.topMargin: -6
        anchors.bottomMargin: -6
        enabled: root.enabled
        cursorShape: Qt.PointingHandCursor

        function at(x) {
            return Math.max(0, Math.min(1, x / root.width));
        }

        onPressed: mouse => {
            root.dragValue = at(mouse.x);
            root.moved(root.dragValue);
        }
        onPositionChanged: mouse => {
            if (!pressed)
                return;
            root.dragValue = at(mouse.x);
            root.moved(root.dragValue);
        }
        onWheel: wheel => root.moved(Math.max(0, Math.min(1, root.value + (wheel.angleDelta.y > 0 ? 0.05 : -0.05))))
    }
}
