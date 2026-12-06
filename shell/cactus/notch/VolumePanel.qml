import QtQuick
import Quickshell.Services.Pipewire
import qs.theme
import qs.common
import qs.panel

// El sonido desde el notch: el volumen de la salida y del micrófono (clic
// en el nombre para silenciar). Elegir otro dispositivo, en Ajustes →
// Sonido.
Item {
    id: root

    readonly property var sink: Pipewire.defaultAudioSink
    readonly property var source: Pipewire.defaultAudioSource

    implicitWidth: 300
    implicitHeight: column.implicitHeight

    PwObjectTracker {
        objects: [root.sink, root.source]
    }

    Column {
        id: column
        width: parent.width
        spacing: 12

        NotchHeader {
            text: I18n.tr("Sonido")
        }

        NotchSlider {
            visible: !!root.sink?.audio
            label: I18n.tr("Salida · %1").arg(root.sink?.description || root.sink?.nickname || "")
            value: root.sink?.audio?.volume ?? 0
            muted: root.sink?.audio?.muted ?? false
            onMoved: v => root.sink.audio.volume = v
        }

        NotchSlider {
            visible: !!root.source?.audio
            label: I18n.tr("Micrófono")
            value: root.source?.audio?.volume ?? 0
            muted: root.source?.audio?.muted ?? false
            onMoved: v => root.source.audio.volume = v
        }

        NotchButton {
            text: I18n.tr("Configuración de sonido")
            onClicked: {
                NotchState.close();
                PanelState.show("sound");
            }
        }
    }
}
