// cactushell: la shell de escritorio de cactus. La genera cactus setup en
// ~/.config/quickshell/cactus; los cambios hechos ahí se pisan.
import QtQuick
import Quickshell
import qs.bar
import qs.dock
import qs.launcher
import qs.lock
import qs.notifications
import qs.panel

ShellRoot {
    Variants {
        model: Quickshell.screens

        Bar {}
    }

    Variants {
        model: Quickshell.screens

        Dock {}
    }

    // Una sola ventana de cada una: el compositor las abre en la pantalla
    // enfocada.
    Launcher {}
    Toasts {}
    Center {}
    Panel {}

    // El menú de energía y el pedido de contraseña (agente de polkit) se
    // cargan aparte: si uno falla (por ejemplo, un servicio de Quickshell que
    // no está), la barra y lo demás siguen andando. El error queda en el
    // registro (cactus shell lo guarda en ~/.local/state/cactus/shell.log).
    LazyLoader {
        active: true
        source: Qt.resolvedUrl("power/PowerMenu.qml")
    }

    LazyLoader {
        active: true
        source: Qt.resolvedUrl("polkit/AuthDialog.qml")
    }

    // Los singletons se crean al usarlos por primera vez: esta referencia
    // carga el bloqueo al iniciar, para que responda al IPC y a la inactividad.
    readonly property var lock: LockState
}
