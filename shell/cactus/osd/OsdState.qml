pragma Singleton

import QtQuick
import Quickshell
import Quickshell.Io
import Quickshell.Services.Pipewire
import qs.common
import qs.config

// El OSD: el cartelito de abajo que aparece un momento al cambiar el
// volumen, el brillo, la distribución del teclado o Bloq Mayús. El volumen
// sale de Pipewire; el brillo lo avisa `cactus osd brightness` (las teclas
// de brillo de Niri) por IPC; el teclado, `niri msg --json event-stream`;
// Bloq Mayús, `cactus osd watch-capslock`.
Singleton {
    id: root

    // "volume", "brightness", "layout" o "caps".
    property string kind: ""
    property real value: 0
    property string text: ""
    property bool shown: false
    // Lo de recién arrancar (el volumen inicial, el teclado inicial) no se
    // muestra.
    property bool ready: false

    readonly property string icon: ({
            volume: root.value <= 0 ? "volume_off" : (root.value < 34 ? "volume_mute" : (root.value < 67 ? "volume_down" : "volume_up")),
            brightness: "light_mode",
            layout: "keyboard",
            caps: "keyboard_capslock"
        })[root.kind] ?? "info"
    readonly property bool hasBar: root.kind === "volume" || root.kind === "brightness"

    function show(kind, value, text) {
        if (!root.ready)
            return;
        root.kind = kind;
        root.value = value;
        root.text = text;
        root.shown = true;
        hide.restart();
    }

    Timer {
        interval: 2500
        running: true
        onTriggered: root.ready = true
    }

    Timer {
        id: hide
        interval: 1800
        onTriggered: root.shown = false
    }

    // Volumen de la salida.
    readonly property var sink: Pipewire.defaultAudioSink
    readonly property var audio: root.sink?.audio ?? null

    PwObjectTracker {
        objects: [root.sink]
    }

    // Al cambiar de salida (enchufar auriculares) no se muestra nada.
    onSinkChanged: {
        root.ready = false;
        settle.restart();
    }

    Timer {
        id: settle
        interval: 800
        onTriggered: root.ready = true
    }

    function showVolume() {
        if (!root.audio)
            return;
        const v = Math.round(root.audio.volume * 100);
        root.show("volume", root.audio.muted ? 0 : v, root.audio.muted ? I18n.tr("Silencio") : v + "%");
    }

    Connections {
        target: root.audio
        ignoreUnknownSignals: true
        function onVolumeChanged() {
            root.showVolume();
        }
        function onMutedChanged() {
            root.showVolume();
        }
    }

    // Distribución del teclado (Niri avisa cuando cambia). También la usa el
    // módulo Teclado de la barra.
    property var layouts: []
    property int layoutIndex: 0

    Process {
        id: niri
        command: ["niri", "msg", "--json", "event-stream"]
        running: true
        stdout: SplitParser {
            onRead: line => {
                let e;
                try {
                    e = JSON.parse(line);
                } catch (err) {
                    return;
                }
                if (e.KeyboardLayoutsChanged) {
                    root.layouts = e.KeyboardLayoutsChanged.keyboard_layouts?.names ?? [];
                    root.layoutIndex = e.KeyboardLayoutsChanged.keyboard_layouts?.current_idx ?? 0;
                } else if (e.KeyboardLayoutSwitched) {
                    root.layoutIndex = e.KeyboardLayoutSwitched.idx ?? 0;
                    if (root.layouts.length > 1)
                        root.show("layout", 0, I18n.tr("Teclado: %1").arg(root.layouts[root.layoutIndex] ?? ""));
                }
            }
        }
        // Si Niri se reinicia (o no está), se vuelve a probar en un rato.
        onExited: retryNiri.start()
    }

    Timer {
        id: retryNiri
        interval: 5000
        onTriggered: niri.running = true
    }

    // Bloq Mayús.
    property string caps: ""

    Process {
        id: capsWatch
        command: [Config.cactus, "osd", "watch-capslock"]
        running: Config.loaded
        stdout: SplitParser {
            onRead: line => {
                const first = root.caps === "";
                root.caps = line.trim();
                if (!first)
                    root.show("caps", 0, root.caps === "on" ? I18n.tr("Bloq Mayús activado") : I18n.tr("Bloq Mayús desactivado"));
            }
        }
        onExited: retryCaps.start()
    }

    Timer {
        id: retryCaps
        interval: 10000
        onTriggered: capsWatch.running = true
    }

    // `qs -c cactus ipc call osd brightness 62` (lo llama cactus osd brightness).
    IpcHandler {
        target: "osd"

        function brightness(percent: int): void {
            root.show("brightness", percent, percent + "%");
        }
    }
}
