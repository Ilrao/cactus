pragma Singleton

import QtQuick
import Quickshell
import Quickshell.Io
import Quickshell.Services.Polkit

// Agente de polkit de cactushell: cuando algo pide permisos de root
// (pkexec, instalar un paquete), AuthDialog pide la contraseña. La
// contraseña va directo del campo a polkit: no se guarda ni pasa por
// cactus. Si ya hay otro agente en la sesión, polkit rechaza este y el
// diálogo nunca aparece. El diseño sigue el de foo-shell (Oarrrr/foo-shell,
// MIT).
Singleton {
    id: root

    readonly property alias registered: agent.isRegistered
    readonly property var flow: agent.flow
    // Hay un pedido que todavía no terminó.
    readonly property bool pending: agent.isActive && root.flow !== null && !root.flow.isCompleted

    // El launcher lo pone en true mientras instala un paquete y está abierto:
    // la contraseña se pide en su ventana y AuthDialog no aparece.
    property bool inLauncher: false

    PolkitAgent {
        id: agent
    }

    IpcHandler {
        target: "polkit"

        // cactus pregunta esto antes de usar pkttyagent en la terminal: si
        // la shell es el agente, la contraseña se pide en su ventana.
        function registered(): bool {
            return agent.isRegistered;
        }
    }
}
