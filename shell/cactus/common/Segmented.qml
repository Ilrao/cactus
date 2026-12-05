import QtQuick
import qs.theme

// Grupo de botones donde se elige uno (perfiles, escalas, modos).
// options: [{ id, label }].
Row {
    id: root

    property var options: []
    property var current
    property bool enabled: true
    signal picked(var id)

    spacing: Theme.pixel ? 14 : 4
    opacity: enabled ? 1 : 0.4

    Repeater {
        model: root.options

        Item {
            id: button

            required property var modelData
            required property int index
            readonly property bool active: modelData.id === root.current
            readonly property bool first: index === 0
            readonly property bool last: index === root.options.length - 1

            width: label.implicitWidth + (Theme.pixel ? 24 : (active ? 52 : 44))
            height: Theme.pixel ? 40 : 48

            Behavior on width {
                NumberAnimation {
                    duration: Theme.animMs
                    easing.type: Easing.OutBack
                }
            }

            Rectangle {
                visible: Theme.pixel
                x: Theme.shadowOffset
                y: Theme.shadowOffset
                width: parent.width
                height: parent.height
                color: Theme.c.shadow
            }

            // Material: los extremos del grupo son redondos; los del medio,
            // apenas redondeados; el elegido es una píldora. Cada lado es un
            // rectángulo con su radio; juntos forman el botón.
            Item {
                anchors.fill: parent
                visible: !Theme.pixel

                readonly property real leftRadius: button.active || button.first ? height / 2 : 8
                readonly property real rightRadius: button.active || button.last ? height / 2 : 8
                readonly property bool same: leftRadius === rightRadius

                // Base con el radio más grande y, si los lados difieren, un
                // rectángulo con el radio chico tapando la mitad de ese lado.
                Rectangle {
                    anchors.fill: parent
                    radius: Math.max(parent.leftRadius, parent.rightRadius)
                    color: button.active ? Theme.c.accent : Theme.c.surfaceHighest
                }

                Rectangle {
                    visible: !parent.same
                    x: parent.leftRadius < parent.rightRadius ? 0 : parent.width / 2
                    width: parent.width / 2
                    height: parent.height
                    radius: Math.min(parent.leftRadius, parent.rightRadius)
                    color: button.active ? Theme.c.accent : Theme.c.surfaceHighest
                }
            }

            Rectangle {
                anchors.fill: parent
                visible: Theme.pixel
                color: button.active ? Theme.c.accent : Theme.c.surfaceHighest
                border.width: Theme.border
                border.color: button.active ? Theme.c.accent : Theme.c.outline
            }

            Text {
                id: label
                anchors.centerIn: parent
                text: button.modelData.label
                color: button.active ? Theme.c.onAccent : Theme.c.text
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 22 : 15
                font.weight: button.active ? Font.DemiBold : Font.Normal
            }

            MouseArea {
                anchors.fill: parent
                enabled: root.enabled
                cursorShape: Qt.PointingHandCursor
                onClicked: root.picked(button.modelData.id)
            }
        }
    }
}
