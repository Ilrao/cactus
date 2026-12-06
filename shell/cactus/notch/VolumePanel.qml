import QtQuick
import Quickshell.Services.Pipewire
import qs.theme
import qs.common
import qs.panel

// El sonido desde el notch: el volumen de la salida y del micrófono (clic
// en el nombre para silenciar) y, debajo de cada uno, los dispositivos de
// ese tipo: el que está en uso va resaltado y tocar otro lo pasa a usar
// (como Ajustes → Sonido, con preferredDefaultAudioSink/Source).
Item {
    id: root

    readonly property var sink: Pipewire.defaultAudioSink
    readonly property var source: Pipewire.defaultAudioSource
    readonly property var devices: Pipewire.nodes.values.filter(n => n.audio && !n.isStream)
    readonly property var outputs: devices.filter(n => n.isSink)
    // Los ".monitor" son lo que suena por una salida, no un micrófono.
    readonly property var inputs: devices.filter(n => !n.isSink && !(n.name ?? "").endsWith(".monitor"))

    implicitWidth: 340
    implicitHeight: column.implicitHeight

    PwObjectTracker {
        objects: [root.sink, root.source]
    }

    // Los dispositivos de un tipo, debajo de su volumen.
    component Devices: Column {
        id: list

        property var nodes: []
        property var current: null
        property bool isSink: true

        width: parent ? parent.width : 300
        spacing: 2

        // Adentro del componente y no en root: Qt 6.12 evalúa los bindings
        // de las filas mientras se borran, cuando root ya no está.
        function label(n) {
            return n?.nickname || n?.description || n?.name || "";
        }

        // El ícono según qué es: la pantalla (HDMI o DisplayPort), Bluetooth,
        // USB, auriculares o, si no se sabe, parlantes o micrófono.
        function deviceIcon(n, isSink) {
            const s = ((n?.name ?? "") + " " + (n?.description ?? "")).toLowerCase();
            if (isSink && /hdmi|displayport|\bdp\b/.test(s))
                return "tv";
            if (/bluez|bluetooth/.test(s))
                return isSink ? "headphones" : "headset_mic";
            if (/headset|headphone|auricular/.test(s))
                return isSink ? "headphones" : "headset_mic";
            if (/usb/.test(s))
                return isSink ? "speaker" : "mic";
            return isSink ? "speaker" : "mic";
        }

        function use(n, isSink) {
            if (isSink)
                Pipewire.preferredDefaultAudioSink = n;
            else
                Pipewire.preferredDefaultAudioSource = n;
        }

        Repeater {
            model: list.nodes

            delegate: NotchRow {
                required property var modelData
                readonly property bool inUse: !!list.current && modelData.name === list.current.name

                icon: list.deviceIcon(modelData, list.isSink)
                label: list.label(modelData)
                detail: inUse ? I18n.tr("En uso") : ""
                highlighted: inUse
                onClicked: if (!inUse)
                    list.use(modelData, list.isSink)
            }
        }
    }

    component Caption: Text {
        x: 4
        color: Theme.notchFgDim
        font.family: Theme.fontBody
        font.pixelSize: Theme.pixel ? 16 : 11
        font.weight: Font.Medium
        font.letterSpacing: Theme.pixel ? 0 : 0.6
        font.capitalization: Font.AllUppercase
    }

    Column {
        id: column
        width: parent.width
        spacing: 12

        NotchHeader {
            text: "Sonido"
        }

        NotchSlider {
            visible: !!root.sink?.audio
            label: I18n.tr("Salida")
            value: root.sink?.audio?.volume ?? 0
            muted: root.sink?.audio?.muted ?? false
            onMoved: v => root.sink.audio.volume = v
        }

        Column {
            visible: root.outputs.length > 0
            width: parent.width
            spacing: 6

            Caption {
                text: I18n.tr("Salidas")
            }

            Devices {
                nodes: root.outputs
                current: root.sink
                isSink: true
            }
        }

        NotchSlider {
            visible: !!root.source?.audio
            label: I18n.tr("Micrófono")
            value: root.source?.audio?.volume ?? 0
            muted: root.source?.audio?.muted ?? false
            onMoved: v => root.source.audio.volume = v
        }

        Column {
            width: parent.width
            spacing: 6

            Caption {
                text: I18n.tr("Entradas")
            }

            Devices {
                visible: root.inputs.length > 0
                nodes: root.inputs
                current: root.source
                isSink: false
            }

            Caption {
                visible: root.inputs.length === 0
                text: I18n.tr("No hay ningún micrófono conectado")
                font.weight: Font.Normal
                font.letterSpacing: 0
                font.capitalization: Font.MixedCase
            }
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
