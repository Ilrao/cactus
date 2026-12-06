import QtQuick
import qs.common

Row {
    id: row

    property var auth: LockState

    spacing: 12

    PowerButton {
        auth: row.auth
        action: "suspend"
        label: I18n.tr("Suspender")
        confirmLabel: I18n.tr("Suspender")
        icon: "bedtime"
    }

    PowerButton {
        auth: row.auth
        action: "reboot"
        label: I18n.tr("Reiniciar")
        confirmLabel: I18n.tr("¿Reiniciar?")
        icon: "restart_alt"
    }

    PowerButton {
        auth: row.auth
        action: "poweroff"
        label: I18n.tr("Apagar")
        confirmLabel: I18n.tr("¿Apagar?")
        icon: "power_settings_new"
    }
}
