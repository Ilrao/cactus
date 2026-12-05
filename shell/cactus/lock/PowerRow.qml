import QtQuick

Row {
    spacing: 12

    PowerButton {
        action: "suspend"
        label: "Suspender"
        confirmLabel: "Suspender"
        icon: "bedtime"
    }

    PowerButton {
        action: "reboot"
        label: "Reiniciar"
        confirmLabel: "¿Reiniciar?"
        icon: "restart_alt"
    }

    PowerButton {
        action: "poweroff"
        label: "Apagar"
        confirmLabel: "¿Apagar?"
        icon: "power_settings_new"
    }
}
