import QtQuick
import Quickshell.Services.Pipewire
import qs.theme
import qs.common

// Volumen de la salida: clic para el panel de sonido, rueda para cambiarlo,
// clic derecho para silenciar. Ícono y porcentaje, solo ícono o solo
// porcentaje.
BarModule {
    id: root

    readonly property var node: Pipewire.defaultAudioSink
    readonly property var audio: root.node?.audio ?? null

    implicitWidth: reading.implicitWidth
    implicitHeight: reading.implicitHeight

    PwObjectTracker {
        objects: [root.node]
    }

    BarReading {
        id: reading
        icon: {
            const a = root.audio;
            if (!a || a.muted || a.volume === 0)
                return "volume_off";
            return a.volume < 0.34 ? "volume_mute" : (a.volume < 0.67 ? "volume_down" : "volume_up");
        }
        label: {
            if (!root.audio)
                return I18n.tr("Sin audio");
            if (root.audio.muted)
                return I18n.tr("Silencio");
            return (root.styleOverride || BarCatalog.moduleStyle("volume")) !== "icon" ? Math.round(root.audio.volume * 100) + "%" : "";
        }
        withGlyph: (root.styleOverride || BarCatalog.moduleStyle("volume")) !== "text"
        tint: root.audio?.muted ? root.fgDim : root.fg
        onClicked: root.openPanel("volume")
        onRightClicked: if (root.audio)
            root.audio.muted = !root.audio.muted
        onWheel: event => {
            if (!root.audio)
                return;
            const step = event.angleDelta.y > 0 ? 0.05 : -0.05;
            root.audio.volume = Math.max(0, Math.min(1, root.audio.volume + step));
        }
    }
}
