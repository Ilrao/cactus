import QtQuick
import Quickshell.Services.Pipewire
import qs.theme
import qs.common

// Volumen y dispositivos de salida y de entrada (PipeWire).
Page {
    id: root

    title: I18n.tr("Sonido")
    subtitle: I18n.tr("Volumen y dispositivos")

    readonly property var devices: Pipewire.nodes.values.filter(n => n.audio && !n.isStream)
    readonly property var sinks: devices.filter(n => n.isSink)
    readonly property var sources: devices.filter(n => !n.isSink && !(n.name ?? "").endsWith(".monitor"))

    PwObjectTracker {
        objects: root.devices
    }

    function label(n) {
        return n.nickname || n.description || n.name;
    }

    component Volume: Card {
        id: card

        property var node
        property var list: []
        property string emptyText
        property bool isSink: true

        width: parent.width
        icon: isSink ? "volume_up" : "mic"
        subtitle: node?.audio ? (node.audio.muted ? I18n.tr("Silenciado") : Math.round(node.audio.volume * 100) + " %") : ""

        Row {
            visible: !!card.node?.audio
            width: parent.width
            spacing: 16

            Slider {
                anchors.verticalCenter: parent.verticalCenter
                width: parent.width - mute.width - 16
                value: card.node?.audio?.volume ?? 0
                enabled: !(card.node?.audio?.muted ?? true)
                onMoved: v => card.node.audio.volume = v
            }

            Button {
                id: mute
                anchors.verticalCenter: parent.verticalCenter
                text: card.node?.audio?.muted ? I18n.tr("Activar") : I18n.tr("Silenciar")
                icon: card.node?.audio?.muted ? "volume_up" : "volume_off"
                onClicked: card.node.audio.muted = !card.node.audio.muted
            }
        }

        Repeater {
            model: card.list

            ItemRow {
                id: dev

                required property var modelData
                readonly property bool current: !!card.node && modelData.name === card.node.name

                width: parent.width
                icon: card.isSink ? "speaker" : "mic"
                title: root.label(modelData)
                detail: current ? I18n.tr("En uso") : ""
                highlighted: current

                Button {
                    visible: !dev.current
                    text: I18n.tr("Usar")
                    onClicked: {
                        if (card.isSink)
                            Pipewire.preferredDefaultAudioSink = dev.modelData;
                        else
                            Pipewire.preferredDefaultAudioSource = dev.modelData;
                    }
                }
            }
        }

        Text {
            visible: card.list.length === 0
            text: card.emptyText
            color: Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 22 : 15
        }
    }

    Volume {
        title: I18n.tr("Salida")
        node: Pipewire.defaultAudioSink
        list: root.sinks
        emptyText: I18n.tr("No hay parlantes ni auriculares.")
    }

    Volume {
        title: I18n.tr("Micrófono")
        node: Pipewire.defaultAudioSource
        list: root.sources
        isSink: false
        emptyText: I18n.tr("No hay micrófonos.")
    }
}
