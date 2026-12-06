pragma Singleton

import QtQuick
import Quickshell
import Quickshell.Io
import qs.config
import qs.common

// Búsqueda de paquetes de los repos oficiales y de AUR para el launcher, y
// su instalación. Busca con `cactus pkg search --json` un rato después de
// dejar de escribir. Instala con `cactus pkg install --json`: sin terminal,
// el avance llega como una línea de JSON por evento y la contraseña la pide
// polkit (el launcher la muestra en su ventana; ver PolkitState.inline).
Singleton {
    id: root

    property var results: []
    property bool loading: false
    property string error: ""
    // La búsqueda pedida más reciente; las respuestas de otras se descartan.
    property string query: ""

    // La instalación en curso (o la última): una sola a la vez.
    // phase: "" (ninguna), "running", "done" o "error".
    property string job: ""
    property string phase: ""
    property real percent: 0
    property string label: ""
    property var log: []
    property string message: ""
    readonly property bool busy: phase === "running"

    function install(name) {
        if (root.busy || name === "")
            return;
        root.job = name;
        root.phase = "running";
        root.percent = 0;
        root.label = I18n.tr("Esperando autorización");
        root.log = [];
        root.message = "";
        installer.command = [Config.cactus, "pkg", "install", "--json", name];
        installer.running = true;
    }

    // Corta la instalación (si todavía no empezó a instalar, no queda nada
    // a medias: pacman todavía no arrancó).
    function cancel() {
        if (!root.busy)
            return;
        installer.cancelled = true;
        installer.running = false;
        root.phase = "";
        root.job = "";
    }

    // Cierra el aviso de una instalación terminada.
    function dismiss() {
        if (!root.busy) {
            root.phase = "";
            root.job = "";
        }
    }

    function handle(e) {
        switch (e.event) {
        case "progress":
            root.percent = Math.max(root.percent, e.percent ?? 0);
            if (e.label)
                root.label = e.label;
            break;
        case "log":
            root.log = root.log.concat([e.text]).slice(-40);
            break;
        case "done":
            root.percent = 100;
            root.phase = "done";
            root.results = root.results.map(p => p.name === root.job ? Object.assign({}, p, {
                    installed: true
                }) : p);
            break;
        case "error":
            if (e.cancelled) {
                root.phase = "";
                root.job = "";
            } else {
                root.phase = "error";
                root.message = e.message ?? I18n.tr("No se pudo instalar.");
            }
            break;
        }
    }

    Process {
        id: installer

        property bool cancelled: false

        onRunningChanged: if (running)
            cancelled = false
        stdout: SplitParser {
            onRead: line => {
                if (installer.cancelled)
                    return;
                try {
                    root.handle(JSON.parse(line));
                } catch (e) {}
            }
        }
        onExited: code => {
            if (installer.cancelled || root.phase !== "running")
                return;
            // Salió sin avisar cómo terminó.
            root.phase = code === 0 ? "done" : "error";
            if (code !== 0)
                root.message = I18n.tr("No se pudo instalar %1.").arg(root.job);
        }
    }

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
                    root.error = I18n.tr("No se pudieron buscar paquetes.");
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
