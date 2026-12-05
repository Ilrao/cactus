// cactushell: la shell de escritorio de cactus. La genera cactus setup en
// ~/.config/quickshell/cactus; los cambios hechos ahí se pisan.
import QtQuick
import Quickshell
import qs.bar
import qs.dock

ShellRoot {
    Variants {
        model: Quickshell.screens

        Bar {}
    }

    Variants {
        model: Quickshell.screens

        Dock {}
    }
}
