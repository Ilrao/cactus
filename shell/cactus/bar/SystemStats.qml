pragma Singleton

import QtQuick
import Quickshell
import Quickshell.Io

// Uso del procesador, memoria, temperatura, disco, tiempo encendido y
// carga, cada 2 segundos mientras alguien lo mira (el módulo Sistema o su
// panel). Sale de /proc y /sys, sin programas aparte.
Singleton {
    id: root

    // Cuántos lo están usando (watch/unwatch).
    property int watchers: 0
    property real cpu: 0
    property real ram: 0
    // °C del procesador (k10temp, coretemp…); -1 si no se pudo leer.
    property real temp: -1
    property real disk: 0
    property real uptime: 0
    property string load: ""
    property var last: null

    function watch() {
        root.watchers++;
    }
    function unwatch() {
        root.watchers = Math.max(0, root.watchers - 1);
    }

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
                root.cpu = total > 0 ? 1 - idle / total : 0;
            else if (total > root.last.total)
                root.cpu = 1 - (idle - root.last.idle) / (total - root.last.total);
            root.last = {
                idle: idle,
                total: total
            };
        }
        const mem = k => Number((lines.find(l => l.startsWith(k + ":")) ?? "").replace(/[^0-9]/g, ""));
        const total = mem("MemTotal");
        if (total > 0)
            root.ram = 1 - mem("MemAvailable") / total;
        for (const l of lines) {
            if (l.startsWith("temp "))
                root.temp = Number(l.slice(5)) / 1000;
            else if (l.startsWith("disk "))
                root.disk = Number(l.slice(5).replace("%", "")) / 100;
            else if (l.startsWith("up "))
                root.uptime = Number(l.slice(3).split(" ")[0]);
            else if (l.startsWith("load "))
                root.load = l.slice(5).split(" ").slice(0, 3).join(" ");
        }
    }

    Process {
        id: reader
        command: ["sh", "-c", "head -n 1 /proc/stat; grep -E '^Mem(Total|Available):' /proc/meminfo; " + "for h in /sys/class/hwmon/hwmon*; do case $(cat $h/name 2>/dev/null) in k10temp|coretemp|zenpower|cpu_thermal|acpitz) echo temp $(cat $h/temp1_input); break;; esac; done; " + "echo disk $(df -P / | awk 'NR==2 {print $5}'); echo up $(cat /proc/uptime); echo load $(cat /proc/loadavg)"]
        stdout: StdioCollector {
            onStreamFinished: root.parse(text)
        }
    }

    Timer {
        interval: 2000
        running: root.watchers > 0
        repeat: true
        triggeredOnStart: true
        onTriggered: reader.running = true
    }
}
