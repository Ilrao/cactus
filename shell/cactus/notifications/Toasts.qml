import QtQuick
import Quickshell
import qs.theme

// Avisos emergentes: arriba a la derecha, debajo de la barra.
PanelWindow {
    id: win

    visible: Notifs.popups.length > 0
    anchors {
        top: true
        right: true
    }
    margins {
        top: 8
        right: 16
    }
    implicitWidth: 380 + Theme.shadowOffset
    implicitHeight: column.implicitHeight + Theme.shadowOffset
    exclusiveZone: 0
    color: "transparent"

    Column {
        id: column
        spacing: 12

        Repeater {
            model: Notifs.popups

            delegate: NotificationCard {
                required property var modelData
                notification: modelData
                popup: true
            }
        }
    }
}
