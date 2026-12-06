import QtQuick
import qs.theme

// Chips para elegir uno de muchos (resoluciones, tasas de refresco). Bajan
// de renglón si no entran. options: [{ id, label }].
Flow {
    id: root

    property var options: []
    property var current
    property bool enabled: true
    signal picked(var id)

    spacing: Theme.pixel ? 12 : 8
    opacity: enabled ? 1 : 0.4

    Repeater {
        model: root.options

        Item {
            id: chip

            required property var modelData
            readonly property bool active: modelData.id === root.current

            width: label.implicitWidth + (Theme.hard ? 22 : 32)
            height: Theme.hard ? 36 : 36

            Rectangle {
                visible: Theme.hard
                x: 4
                y: 4
                width: parent.width
                height: parent.height
                color: Theme.c.shadow
            }

            Rectangle {
                anchors.fill: parent
                radius: Theme.radius(chip.active ? 18 : 8)
                color: chip.active ? Theme.c.accentContainer : (Theme.hard ? Theme.c.surfaceHighest : "transparent")
                border.width: Theme.hard ? Theme.border : (chip.active ? 0 : 1)
                border.color: Theme.hard && chip.active ? Theme.c.accent : Theme.c.outline

                Behavior on radius {
                    NumberAnimation {
                        duration: Theme.animMs
                    }
                }
            }

            Text {
                id: label
                anchors.centerIn: parent
                text: (chip.active && !Theme.hard ? "✓ " : "") + chip.modelData.label
                color: chip.active ? Theme.c.onAccentContainer : Theme.c.text
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 21 : 14
                font.weight: chip.active ? Font.DemiBold : Font.Normal
            }

            MouseArea {
                anchors.fill: parent
                enabled: root.enabled
                cursorShape: Qt.PointingHandCursor
                onClicked: root.picked(chip.modelData.id)
            }
        }
    }
}
