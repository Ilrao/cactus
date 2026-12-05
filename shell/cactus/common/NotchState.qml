pragma Singleton

import QtQuick
import Quickshell
import Quickshell.Io

// Qué panel está desplegado desde el notch (el centro de la barra): las
// notificaciones, el calendario, la música, la red, el Bluetooth, el sonido
// o el sistema. Uno a la vez; los abren los módulos de la barra y el IPC
// `qs -c cactus ipc call notch toggle|open <panel>` y `notch close`.
Singleton {
    id: root

    // "" si no hay ninguno.
    property string panel: ""
    // La pantalla donde se abrió (null: la primera).
    property var screen: null

    function open(id, screen) {
        root.screen = screen ?? null;
        root.panel = id;
    }

    function toggle(id, screen) {
        if (root.panel === id)
            root.close();
        else
            root.open(id, screen);
    }

    function close() {
        root.panel = "";
    }

    IpcHandler {
        target: "notch"

        function toggle(panel: string): void {
            root.toggle(panel, null);
        }

        function open(panel: string): void {
            root.open(panel, null);
        }

        function close(): void {
            root.close();
        }
    }
}
