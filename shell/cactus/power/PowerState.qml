pragma Singleton

import QtQuick
import Quickshell
import Quickshell.Io
import qs.lock
import qs.common

// Menú de energía: bloquear, suspender, cerrar sesión, reiniciar o apagar.
// Se abre con Mod+Esc, desde la barra o con
// `qs -c cactus ipc call power toggle|show|hide`.
Singleton {
    id: root

    property bool open: false
    // La opción marcada (con el teclado o el mouse).
    property int selected: 0
    // La que espera confirmación (cerrar sesión, reiniciar o apagar).
    property string armed: ""

    // confirm: hace falta tocarla dos veces (lo que cierra todo).
    readonly property var actions: [
        {
            id: "lock",
            label: I18n.tr("Bloquear"),
            icon: "lock",
            key: "B",
            confirm: false
        },
        {
            id: "suspend",
            label: I18n.tr("Suspender"),
            icon: "bedtime",
            key: "S",
            confirm: false
        },
        {
            id: "logout",
            label: I18n.tr("Cerrar sesión"),
            icon: "logout",
            key: "C",
            confirm: true
        },
        {
            id: "reboot",
            label: I18n.tr("Reiniciar"),
            icon: "restart_alt",
            key: "R",
            confirm: true
        },
        {
            id: "poweroff",
            label: I18n.tr("Apagar"),
            icon: "power_settings_new",
            key: "A",
            confirm: true
        }
    ]

    function show() {
        root.selected = 0;
        root.armed = "";
        root.open = true;
    }

    function hide() {
        root.open = false;
        root.armed = "";
    }

    // Elige una opción: si pide confirmación, la primera vez solo la arma.
    function choose(index) {
        const a = root.actions[index];
        if (!a)
            return;
        root.selected = index;
        if (a.confirm && root.armed !== a.id) {
            root.armed = a.id;
            return;
        }
        root.hide();
        root.run(a.id);
    }

    function run(id) {
        switch (id) {
        case "lock":
            LockState.lock();
            break;
        case "suspend":
            LockState.suspend();
            break;
        case "logout":
            Quickshell.execDetached(["niri", "msg", "action", "quit", "--skip-confirmation"]);
            break;
        case "reboot":
            Quickshell.execDetached(["systemctl", "reboot"]);
            break;
        case "poweroff":
            Quickshell.execDetached(["systemctl", "poweroff"]);
            break;
        }
    }

    IpcHandler {
        target: "power"

        function toggle(): void {
            if (root.open)
                root.hide();
            else
                root.show();
        }

        function show(): void {
            root.show();
        }

        function hide(): void {
            root.hide();
        }
    }
}
