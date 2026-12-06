pragma Singleton

import QtQuick
import Quickshell
import Quickshell.Io
import qs.config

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
        command: [Config.cactus, "weather", "--json"]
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

    Timer {
        interval: 10 * 60 * 1000
        running: root.watchers > 0 && Config.loaded
        repeat: true
        triggeredOnStart: true
        onTriggered: fetch.running = true
    }
}
