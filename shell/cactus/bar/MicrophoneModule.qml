import QtQuick
import Quickshell.Services.Pipewire
import qs.theme

// Micrófono: clic para silenciarlo, rueda para el volumen, clic derecho
// para el panel de sonido.
BarModule {
    id: root

    readonly property var node: Pipewire.defaultAudioSource
    readonly property var audio: root.node?.audio ?? null

    shown: !!root.node
    implicitWidth: reading.implicitWidth
    implicitHeight: reading.implicitHeight

    PwObjectTracker {
        objects: [root.node]
    }

    BarReading {
        id: reading
        icon: root.audio?.muted ? "mic_off" : "mic"
        label: root.audio && !root.audio.muted && BarCatalog.option("microphone", "percent") ? Math.round(root.audio.volume * 100) + "%" : ""
        tint: root.audio?.muted ? Theme.c.accent2 : root.fg
        onRightClicked: root.openPanel("volume")
        onClicked: if (root.audio)
            root.audio.muted = !root.audio.muted
        onWheel: event => {
            if (!root.audio)
                return;
            const step = event.angleDelta.y > 0 ? 0.05 : -0.05;
            root.audio.volume = Math.max(0, Math.min(1, root.audio.volume + step));
        }
    }
}
