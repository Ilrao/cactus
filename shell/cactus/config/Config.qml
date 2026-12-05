pragma Singleton

import QtQuick
import Quickshell
import Quickshell.Io

// Lo que cactus setup deja en ~/.config/cactus/shell.json: apps fijadas en
// el dock ({id, name} de su .desktop) y los comandos de Tuna y del buscador.
Singleton {
    id: root

    property var pinned: []
    property var tuna: ["cactus", "tuna"]
    property var launcher: ["fuzzel"]

    // Busca una app por el id de su .desktop, por su StartupWMClass o, si
    // no, por el nombre visible.
    function findApp(id, name) {
        const byId = DesktopEntries.heuristicLookup(id);
        if (byId)
            return byId;
        const wanted = (name || id).toLowerCase();
        return DesktopEntries.applications.values.find(e => e.name.toLowerCase() === wanted) ?? null;
    }

    FileView {
        path: (Quickshell.env("XDG_CONFIG_HOME") || Quickshell.env("HOME") + "/.config") + "/cactus/shell.json"
        watchChanges: true
        onFileChanged: reload()
        onLoaded: {
            try {
                const cfg = JSON.parse(text());
                root.pinned = cfg.pinned ?? [];
                root.tuna = cfg.tuna ?? root.tuna;
                root.launcher = cfg.launcher ?? root.launcher;
            } catch (e) {
                console.warn("cactushell: shell.json inválido:", e);
            }
        }
    }
}
