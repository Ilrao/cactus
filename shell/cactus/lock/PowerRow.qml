import QtQuick

Row {
    spacing: 12

    PowerButton {
        action: "suspend"
        label: "Suspender"
        confirmLabel: "Suspender"
    }

    PowerButton {
        action: "reboot"
        label: "Reiniciar"
        confirmLabel: "¿Reiniciar?"
    }

    PowerButton {
        action: "poweroff"
        label: "Apagar"
        confirmLabel: "¿Apagar?"
    }
}
