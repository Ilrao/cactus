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
import qs.power
import qs.polkit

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
    PowerMenu {}
    // Pide la contraseña cuando algo necesita root (agente de polkit).
    AuthDialog {}

    // Los singletons se crean al usarlos por primera vez: esta referencia
    // carga el bloqueo al iniciar, para que responda al IPC y a la inactividad.
    readonly property var lock: LockState
}
