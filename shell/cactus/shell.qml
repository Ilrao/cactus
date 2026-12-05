// cactushell: la shell de escritorio de cactus. La genera cactus setup en
// ~/.config/quickshell/cactus; los cambios hechos ahí se pisan.
import QtQuick
import Quickshell
import qs.bar
import qs.dock
import qs.launcher
import qs.notifications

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
}
