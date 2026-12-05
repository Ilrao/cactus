import QtQuick
import qs.theme
import qs.notifications
import qs.common

// Campanita: cuántas notificaciones hay; clic abre el centro.
BarModule {
    id: root

    readonly property int count: Notifs.all.length

    implicitWidth: reading.implicitWidth
    implicitHeight: reading.implicitHeight

    BarReading {
        id: reading
        icon: Notifs.dnd ? "notifications_off" : (root.count > 0 ? "notifications_active" : "notifications")
        label: Notifs.dnd || root.count === 0 || !BarCatalog.option("notifications", "count") ? "" : String(root.count)
        tint: root.count > 0 && !Notifs.dnd ? Theme.c.accent : Theme.c.textDim
        onClicked: NotchState.toggle("notifications", root.screen)
    }
}
