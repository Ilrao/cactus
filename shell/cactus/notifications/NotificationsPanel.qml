import QtQuick
import qs.theme
import qs.common

// Las notificaciones dentro del notch: "No molestar", la lista (cada una se
// descarta con la cruz) y "Borrar todo".
Item {
    id: root

    implicitWidth: 400
    implicitHeight: column.implicitHeight

    Column {
        id: column

        width: parent.width
        spacing: 10

        Item {
            width: parent.width
            height: 36

            Row {
                anchors.verticalCenter: parent.verticalCenter
                x: 4
                spacing: 8

                Text {
                    anchors.verticalCenter: parent.verticalCenter
                    text: I18n.tr("Notificaciones")
                    color: Theme.notchFg
                    font.family: Theme.fontDisplay
                    font.pixelSize: Theme.pixel ? 13 : 16
                    font.weight: Font.Medium
                }

                // Cuántas hay.
                Rectangle {
                    visible: Notifs.all.length > 0
                    anchors.verticalCenter: parent.verticalCenter
                    width: Math.max(height, countText.implicitWidth + 12)
                    height: Theme.hard ? 22 : 20
                    radius: Theme.radius(10)
                    color: Theme.c.accent2

                    Text {
                        id: countText
                        anchors.centerIn: parent
                        text: Notifs.all.length
                        color: Qt.darker(Theme.c.accent2, 4)
                        font.family: Theme.fontBody
                        font.pixelSize: Theme.pixel ? 18 : 12
                        font.weight: Font.Bold
                    }
                }
            }

            Row {
                anchors.right: parent.right
                anchors.verticalCenter: parent.verticalCenter
                spacing: 10

                Text {
                    anchors.verticalCenter: parent.verticalCenter
                    text: I18n.tr("No molestar")
                    color: Theme.notchFgDim
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 18 : 13
                }

                Switch {
                    anchors.verticalCenter: parent.verticalCenter
                    checked: Notifs.dnd
                    onToggled: on => Notifs.dnd = on
                }
            }
        }

        // Con No molestar, los avisos no aparecen arriba: esperan acá.
        Rectangle {
            visible: Notifs.dnd
            width: parent.width
            height: dndRow.implicitHeight + 20
            radius: Theme.radius(16)
            color: Theme.notchRaised
            border.width: Theme.hard ? 3 : 0
            border.color: Theme.c.accent

            Row {
                id: dndRow
                x: 12
                anchors.verticalCenter: parent.verticalCenter
                width: parent.width - 24
                spacing: 10

                Icon {
                    anchors.verticalCenter: parent.verticalCenter
                    name: "bedtime"
                    size: 18
                    filled: true
                    color: Theme.c.accent
                }

                Text {
                    anchors.verticalCenter: parent.verticalCenter
                    width: parent.width - 28
                    text: I18n.tr("No molestar: los avisos esperan acá y no aparecen arriba.")
                    color: Theme.notchFg
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 18 : 13
                    wrapMode: Text.Wrap
                }
            }
        }

        ListView {
            id: list
            width: parent.width
            height: Math.min(contentHeight, 520)
            visible: count > 0
            clip: true
            spacing: 8
            interactive: contentHeight > height
            model: Notifs.all

            delegate: NotificationCard {
                required property var modelData
                width: list.width
                notification: modelData
            }
        }

        Text {
            visible: Notifs.all.length === 0
            width: parent.width
            topPadding: 16
            bottomPadding: 16
            horizontalAlignment: Text.AlignHCenter
            text: I18n.tr("No hay notificaciones")
            color: Theme.notchFgDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 20 : 14
        }

        Rectangle {
            visible: Notifs.all.length > 0
            width: parent.width
            height: 40
            radius: Theme.radius(20)
            color: clearArea.containsMouse ? Theme.notchTrack : Theme.notchRaised

            Text {
                anchors.centerIn: parent
                text: I18n.tr("Borrar todo")
                color: Theme.notchFg
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 19 : 14
                font.weight: Font.Medium
            }

            MouseArea {
                id: clearArea
                anchors.fill: parent
                hoverEnabled: true
                cursorShape: Qt.PointingHandCursor
                onClicked: Notifs.clear()
            }
        }
    }
}
