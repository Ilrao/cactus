import QtQuick
import Quickshell.Io
import qs.theme
import qs.common

// Uso del procesador y de la memoria, cada 2 segundos (de /proc).
BarModule {
    id: root

    readonly property bool cpu: BarCatalog.option("system", "cpu")
    readonly property bool ram: BarCatalog.option("system", "ram")
    property real cpuUsage: 0
    property real ramUsage: 0
    // Para calcular el uso del procesador entre una lectura y otra.
    property var last: null

    shown: root.cpu || root.ram
    implicitWidth: row.implicitWidth
    implicitHeight: row.implicitHeight

    function parse(text) {
        const lines = text.split("\n");
        const stat = lines.find(l => l.startsWith("cpu "));
        if (stat) {
            const n = stat.trim().split(/\s+/).slice(1).map(Number);
            const idle = n[3] + (n[4] || 0);
            const total = n.reduce((a, b) => a + b, 0);
            // La primera vez, el promedio desde que prendió la compu; después,
            // lo de los últimos 2 segundos.
            if (!root.last)
                root.cpuUsage = total > 0 ? 1 - idle / total : 0;
            else if (total > root.last.total)
                root.cpuUsage = 1 - (idle - root.last.idle) / (total - root.last.total);
            root.last = {
                idle: idle,
                total: total
            };
        }
        const mem = k => Number((lines.find(l => l.startsWith(k + ":")) ?? "").replace(/[^0-9]/g, ""));
        const total = mem("MemTotal");
        if (total > 0)
            root.ramUsage = 1 - mem("MemAvailable") / total;
    }

    Process {
        id: reader
        command: ["sh", "-c", "head -n 1 /proc/stat; grep -E '^Mem(Total|Available):' /proc/meminfo"]
        stdout: StdioCollector {
            onStreamFinished: root.parse(text)
        }
    }

    Timer {
        interval: 2000
        running: root.shown
        repeat: true
        triggeredOnStart: true
        onTriggered: reader.running = true
    }

    Row {
        id: row
        anchors.verticalCenter: parent.verticalCenter
        spacing: 12

        BarReading {
            visible: root.cpu
            icon: "memory"
            label: Math.round(root.cpuUsage * 100) + "%"
            tint: root.cpuUsage > 0.85 ? Theme.c.accent2 : Theme.c.text
        }

        BarReading {
            visible: root.ram
            icon: "memory_alt"
            label: Math.round(root.ramUsage * 100) + "%"
            tint: root.ramUsage > 0.9 ? Theme.c.accent2 : Theme.c.text
        }
    }
}
