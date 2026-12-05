pragma Singleton

import QtQuick
import Quickshell
import Quickshell.Io
import qs.config

// Mostrar u ocultar el dock desde afuera:
// `qs -c cactus ipc call dock toggle|show|hide|auto` (Mod+D usa toggle).
Singleton {
    id: root

    // El modo al que vuelve "toggle" después de ocultarlo.
    property string lastShown: "always"

    function toggle() {
        if (Config.dockMode === "hidden") {
            Config.setDockMode(root.lastShown);
        } else {
            root.lastShown = Config.dockMode;
            Config.setDockMode("hidden");
        }
    }

    IpcHandler {
        target: "dock"

        function toggle(): void {
            root.toggle();
        }

        function show(): void {
            Config.setDockMode("always");
        }

        function hide(): void {
            Config.setDockMode("hidden");
        }

        function auto(): void {
            Config.setDockMode("auto");
        }

        // always, auto o hidden.
        function mode(): string {
            return Config.dockMode;
        }
    }
}
