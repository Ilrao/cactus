pragma Singleton

import QtQuick
import Quickshell
import Quickshell.Io
import qs.config
import qs.common

// El clima (de `cactus weather --json`, que lo guarda media hora): el
// módulo Clima y el pronóstico del calendario.
Singleton {
    id: root

    property var report: null
    property int watchers: 0
    readonly property bool ready: root.report !== null

    function watch() {
        root.watchers++;
    }
    function unwatch() {
        root.watchers = Math.max(0, root.watchers - 1);
    }

    Process {
        id: fetch
        // La descripción, en el idioma de la interfaz.
        command: [Config.cactus, "weather", "--json", "--lang", I18n.language]
        stdout: StdioCollector {
            onStreamFinished: {
                try {
                    const r = JSON.parse(text);
                    if (r.report)
                        root.report = r.report;
                } catch (e) {}
            }
        }
    }

    // Al cambiar de idioma, se vuelve a pedir (con la descripción traducida).
    Connections {
        target: I18n
        function onLanguageChanged() {
            if (root.watchers > 0 && Config.loaded)
                fetch.running = true;
        }
    }

    Timer {
        interval: 10 * 60 * 1000
        running: root.watchers > 0 && Config.loaded
        repeat: true
        triggeredOnStart: true
        onTriggered: fetch.running = true
    }
}
