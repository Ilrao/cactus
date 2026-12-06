pragma Singleton

import QtQuick
import Quickshell
import Quickshell.Io

// Lo que cactus setup deja en ~/.config/cactus/shell.json: apps fijadas en
// el dock ({id, name} de su .desktop), la ruta de cactus, los comandos de Tuna
// los minutos sin uso hasta bloquear la pantalla (0 lo desactiva), y lo
// que se elige en Ajustes: el dock, las animaciones y el idioma.
Singleton {
    id: root

    property var pinned: []
    property string cactus: "cactus"
    property var tuna: ["cactus", "tuna"]
    property var tunaChat: ["cactus", "tuna", "chat"]
    property var tunaVoice: ["cactus", "tuna", "voice"]
    // cactus en una terminal flotante, para lo que pide escribir algo.
    property var tool: ["foot", "--app-id=dev.cactus.tool", "cactus"]
    property int lockAfterMinutes: 10
    // Dock: "always" (siempre a la vista), "auto" (aparece al llevar el mouse
    // al borde de abajo) o "hidden" (no se muestra).
    property string dockMode: "always"
    // Tamaño de los íconos del dock: "small", "medium" o "large".
    property string dockSize: "medium"
    // Con false, las ventanas de la shell aparecen y se van sin animación.
    property bool animations: true
    // Idioma de la interfaz: "es", "en", "pt" o "ja" (vacío = el de LANG).
    // Lo deja la instalación y se cambia en Ajustes → Idioma; I18n lo usa.
    property string language: ""
    // Ya se leyó shell.json (o no está): hasta entonces cactus es "cactus" a
    // secas, que falla si ~/.local/bin no está en el PATH de la sesión. Lo
    // que corre cactus al arrancar espera esto.
    property bool loaded: false
    // La barra: position ("top" o "bottom"), style ("pills" o "solid"),
    // autohide, layout (zonas con grupos de módulos) y options (las de cada
    // módulo). Lo arma y lo lee BarCatalog.
    property var bar: ({})

    // Busca una app por el id de su .desktop, por su StartupWMClass o, si
    // no, por el nombre visible.
    function findApp(id, name) {
        const byId = DesktopEntries.heuristicLookup(id);
        if (byId)
            return byId;
        const wanted = (name || id).toLowerCase();
        return DesktopEntries.applications.values.find(e => e.name.toLowerCase() === wanted) ?? null;
    }

    // Guarda una opción en shell.json sin tocar lo demás (cactus setup
    // respeta estos valores).
    function save(key, value) {
        let cfg = {};
        try {
            cfg = JSON.parse(file.text());
        } catch (e) {}
        cfg[key] = value;
        file.setText(JSON.stringify(cfg, null, 2) + "\n");
    }

    function setLockAfterMinutes(minutes) {
        root.lockAfterMinutes = minutes;
        save("lockAfterMinutes", minutes);
    }

    function setDockMode(mode) {
        root.dockMode = mode;
        save("dockMode", mode);
    }

    function setDockSize(size) {
        root.dockSize = size;
        save("dockSize", size);
    }

    // Cambia una clave de la barra (position, style, height, autohide,
    // layout u options) sin tocar las demás.
    function setBar(key, value) {
        const b = Object.assign({}, root.bar);
        b[key] = value;
        root.bar = b;
        save("bar", b);
    }

    function setLanguage(lang) {
        root.language = lang;
        save("language", lang);
    }

    function setAnimations(on) {
        root.animations = on;
        save("animations", on);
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
                root.tool = cfg.tool ?? root.tool;
                root.lockAfterMinutes = cfg.lockAfterMinutes ?? root.lockAfterMinutes;
                root.dockMode = ["always", "auto", "hidden"].includes(cfg.dockMode) ? cfg.dockMode : "always";
                root.dockSize = ["small", "medium", "large"].includes(cfg.dockSize) ? cfg.dockSize : "medium";
                root.animations = cfg.animations ?? true;
                root.language = typeof cfg.language === "string" ? cfg.language : "";
                root.bar = (cfg.bar && typeof cfg.bar === "object") ? cfg.bar : {};
            } catch (e) {
                console.warn("cactushell: shell.json inválido:", e);
            }
            root.loaded = true;
        }
        onLoadFailed: root.loaded = true
    }
}
