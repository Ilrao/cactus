pragma Singleton

import QtQuick
import Quickshell
import Quickshell.Io

// Estado del launcher. Se abre con el atajo de Niri (Mod+Espacio), que
// llama a `qs -c cactus ipc call launcher toggle`, o con el botón del dock.
Singleton {
    id: root

    property bool open: false
    property string query: ""
    // all | apps | actions | packages | tuna
    property string mode: "all"

    // En el filtro de paquetes, cada cambio de búsqueda consulta los repos.
    onQueryChanged: if (mode === "packages")
        Packages.search(query)
    onModeChanged: if (mode === "packages")
        Packages.search(query)

    function show() {
        root.query = "";
        root.mode = "all";
        root.open = true;
    }

    function hide() {
        root.open = false;
    }

    IpcHandler {
        target: "launcher"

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
