import QtQuick
import qs.theme
import qs.common
import qs.notifications

// Campanita: con notificaciones, un globito rojo con la cantidad; clic
// despliega el centro desde el notch.
BarModule {
    id: root

    readonly property int count: Notifs.all.length
    readonly property bool badge: root.count > 0 && !Notifs.dnd && !Notifs.centerOpen && BarCatalog.option("notifications", "count")

    implicitWidth: row.implicitWidth
    implicitHeight: 24

    Row {
        id: row
        anchors.verticalCenter: parent.verticalCenter
        spacing: 5

        Icon {
            anchors.verticalCenter: parent.verticalCenter
            name: Notifs.dnd ? "notifications_off" : "notifications"
            size: Theme.pixel ? 18 : 16
            filled: Notifs.centerOpen
            color: root.fg
        }

        Rectangle {
            visible: root.badge
            anchors.verticalCenter: parent.verticalCenter
            width: Math.max(18, number.implicitWidth + 10)
            height: 18
            radius: Theme.radius(9)
            color: Theme.c.accent2

            Text {
                id: number
                anchors.centerIn: parent
                text: root.count > 99 ? "99+" : String(root.count)
                color: Theme.c.onAccent
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 14 : 11
                font.weight: Font.Bold
            }
        }
    }

    MouseArea {
        anchors.fill: parent
        anchors.margins: -6
        cursorShape: Qt.PointingHandCursor
        onClicked: root.openPanel("notifications")
    }
}
