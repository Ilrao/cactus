import QtQuick

Row {
    id: row

    property var auth: LockState

    spacing: 12

    PowerButton {
        auth: row.auth
        action: "suspend"
        label: "Suspender"
        confirmLabel: "Suspender"
        icon: "bedtime"
    }

    PowerButton {
        auth: row.auth
        action: "reboot"
        label: "Reiniciar"
        confirmLabel: "¿Reiniciar?"
        icon: "restart_alt"
    }

    PowerButton {
        auth: row.auth
        action: "poweroff"
        label: "Apagar"
        confirmLabel: "¿Apagar?"
        icon: "power_settings_new"
    }
}
