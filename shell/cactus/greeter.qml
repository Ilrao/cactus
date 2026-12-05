// Pantalla de inicio de cactus: la abre greetd (con un Niri mínimo, ver
// `cactus greeter install`) y, al entrar, abre la sesión de Niri. Usa el
// diseño del bloqueo (qs.lock) con el estado de qs.greeter.
import QtQuick
import Quickshell
import Quickshell.Wayland
import qs.theme
import qs.lock
import qs.greeter

ShellRoot {
    Variants {
        model: Quickshell.screens

        PanelWindow {
            id: win

            required property var modelData
            readonly property bool main: modelData === Quickshell.screens[0]

            screen: modelData
            anchors {
                top: true
                bottom: true
                left: true
                right: true
            }
            exclusionMode: ExclusionMode.Ignore
            focusable: win.main
            color: Theme.c.bg
            WlrLayershell.layer: WlrLayer.Overlay
            WlrLayershell.keyboardFocus: win.main ? WlrKeyboardFocus.Exclusive : WlrKeyboardFocus.None
            WlrLayershell.namespace: "cactus-greeter"

            LockScreen {
                anchors.fill: parent
                auth: GreeterState
                greeter: true
            }
        }
    }
}
