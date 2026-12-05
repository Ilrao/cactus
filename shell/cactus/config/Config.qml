pragma Singleton

import QtQuick
import Quickshell
import Quickshell.Io

// Lo que cactus setup deja en ~/.config/cactus/shell.json: apps fijadas en
// el dock ({id, name} de su .desktop), la ruta de cactus, los comandos de Tuna
// y los minutos sin uso hasta bloquear la pantalla (0 lo desactiva).
Singleton {
    id: root

    property var pinned: []
    property string cactus: "cactus"
    property var tuna: ["cactus", "tuna"]
    property var tunaChat: ["cactus", "tuna", "chat"]
    property var tunaVoice: ["cactus", "tuna", "voice"]
    property var pkgInstall: ["cactus", "pkg", "install"]
    // cactus en una terminal flotante, para lo que pide escribir algo.
    property var tool: ["foot", "--app-id=dev.cactus.tool", "cactus"]
    property int lockAfterMinutes: 10

    // Busca una app por el id de su .desktop, por su StartupWMClass o, si
    // no, por el nombre visible.
    function findApp(id, name) {
        const byId = DesktopEntries.heuristicLookup(id);
        if (byId)
            return byId;
        const wanted = (name || id).toLowerCase();
        return DesktopEntries.applications.values.find(e => e.name.toLowerCase() === wanted) ?? null;
    }

    // Cambia los minutos del bloqueo y los guarda en shell.json, sin tocar
    // lo demás (cactus setup respeta este valor).
    function setLockAfterMinutes(minutes) {
        root.lockAfterMinutes = minutes;
        let cfg = {};
        try {
            cfg = JSON.parse(file.text());
        } catch (e) {}
        cfg.lockAfterMinutes = minutes;
        file.setText(JSON.stringify(cfg, null, 2) + "\n");
    }

    FileView {
        id: file

        path: (Quickshell.env("XDG_CONFIG_HOME") || Quickshell.env("HOME") + "/.config") + "/cactus/shell.json"
        watchChanges: true
        onFileChanged: reload()
        onLoaded: {
            try {
                const cfg = JSON.parse(text());
                root.pinned = cfg.pinned ?? [];
                root.cactus = cfg.cactus ?? root.cactus;
                root.tuna = cfg.tuna ?? root.tuna;
                root.tunaChat = cfg.tunaChat ?? root.tunaChat;
                root.tunaVoice = cfg.tunaVoice ?? root.tunaVoice;
                root.pkgInstall = cfg.pkgInstall ?? root.pkgInstall;
                root.tool = cfg.tool ?? root.tool;
                root.lockAfterMinutes = cfg.lockAfterMinutes ?? root.lockAfterMinutes;
            } catch (e) {
                console.warn("cactushell: shell.json inválido:", e);
            }
        }
    }
}
