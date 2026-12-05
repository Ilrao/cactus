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

            Text {
                anchors.verticalCenter: parent.verticalCenter
                x: 4
                text: "Notificaciones"
                color: Theme.notchFg
                font.family: Theme.pixel ? Theme.fontDisplay : Theme.fontBody
                font.pixelSize: Theme.pixel ? 13 : 16
                font.weight: Font.Medium
            }

            Row {
                anchors.right: parent.right
                anchors.verticalCenter: parent.verticalCenter
                spacing: 10

                Text {
                    anchors.verticalCenter: parent.verticalCenter
                    text: "No molestar"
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
            text: "No hay notificaciones"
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
                text: "Borrar todo"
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
