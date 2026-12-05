pragma Singleton

import QtQuick
import Quickshell
import Quickshell.Io
import qs.config

// Búsqueda de paquetes de los repos oficiales y de AUR para el launcher.
// Corre `cactus pkg search --json` un rato después de dejar de escribir.
Singleton {
    id: root

    property var results: []
    property bool loading: false
    property string error: ""
    // La búsqueda pedida más reciente; las respuestas de otras se descartan.
    property string query: ""

    function search(q) {
        root.query = q.trim();
        if (root.query.length < 2) {
            debounce.stop();
            root.results = [];
            root.error = "";
            root.loading = false;
            return;
        }
        root.loading = true;
        debounce.restart();
    }

    Timer {
        id: debounce
        interval: 350
        onTriggered: {
            proc.running = false;
            proc.command = [Config.cactus, "pkg", "search", "--json", "--limit", "30", root.query];
            proc.running = true;
        }
    }

    Process {
        id: proc

        stdout: StdioCollector {
            onStreamFinished: {
                let r;
                try {
                    r = JSON.parse(text);
                } catch (e) {
                    root.loading = false;
                    root.error = "No se pudieron buscar paquetes.";
                    return;
                }
                if (r.query !== root.query)
                    return; // respuesta de una búsqueda vieja
                root.loading = false;
                root.results = r.packages ?? [];
                root.error = r.error ?? "";
            }
        }
    }
}
