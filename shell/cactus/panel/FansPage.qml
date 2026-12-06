import QtQuick
import Quickshell
import Quickshell.Io
import qs.theme
import qs.config
import qs.common

// Temperaturas, ventiladores y modos de ventilación. Con CoolerControl se
// cambian los modos; sin él, solo se leen los sensores del kernel.
Page {
    id: root

    property var status: null
    readonly property bool cc: status?.source === "coolercontrol"

    title: I18n.tr("Coolers")
    subtitle: !status ? I18n.tr("Leyendo sensores…") : (cc ? I18n.tr("Las curvas se aplican con CoolerControl") : I18n.tr("Solo lectura: sensores del sistema"))

    Process {
        id: reader
        command: [Config.cactus, "fans", "status", "--json"]
        running: true
        stdout: StdioCollector {
            onStreamFinished: {
                try {
                    root.status = JSON.parse(text);
                } catch (e) {}
            }
        }
    }

    Timer {
        interval: 2000
        repeat: true
        running: true
        onTriggered: if (!reader.running)
            reader.running = true
    }

    // Una tarjeta por tipo: CPU, GPU, líquido (o disco si no hay líquido).
    readonly property var highlights: {
        const temps = status?.temps ?? [];
        const out = [];
        for (const kind of ["cpu", "gpu", "liquid", "disk"]) {
            const t = temps.filter(t => t.kind === kind).sort((a, b) => b.c - a.c)[0];
            if (t && out.length < 3)
                out.push(t);
        }
        return out;
    }

    readonly property var kindNames: ({
            cpu: "CPU",
            gpu: "GPU",
            liquid: I18n.tr("Líquido"),
            disk: I18n.tr("Disco")
        })

    function setMode(uid) {
        Quickshell.execDetached([Config.cactus, "fans", "mode", uid]);
        root.status.activeMode = uid;
        root.status = Object.assign({}, root.status);
    }

    Card {
        visible: root.status?.needsToken ?? false
        width: parent.width
        title: I18n.tr("Falta darle acceso a cactus")
        icon: "key"

        Text {
            width: parent.width
            text: I18n.tr("CoolerControl está corriendo, pero pide contraseña. Con \"Dar acceso\" se abre una terminal que la pide una sola vez.")
            color: Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 22 : 15
            wrapMode: Text.Wrap
        }

        Button {
            text: I18n.tr("Dar acceso")
            icon: "key"
            filled: true
            onClicked: Quickshell.execDetached(Config.tool.concat(["fans", "connect"]))
        }
    }

    Item {
        visible: root.cc
        width: parent.width
        height: modes.height

        Segmented {
            id: modes
            options: (root.status?.modes ?? []).map(m => ({
                        id: m.uid,
                        label: m.name
                    }))
            current: root.status?.activeMode ?? ""
            onPicked: id => root.setMode(id)
        }

        Text {
            visible: (root.status?.modes ?? []).length === 0
            anchors.verticalCenter: parent.verticalCenter
            text: I18n.tr("Armá modos en CoolerControl (por ejemplo Silencioso y Rendimiento) y elegilos desde acá.")
            color: Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 22 : 15
        }

        Button {
            anchors.right: parent.right
            anchors.verticalCenter: parent.verticalCenter
            text: I18n.tr("Editar curvas")
            icon: "tune"
            onClicked: Quickshell.execDetached(["coolercontrol"])
        }
    }

    Row {
        width: parent.width
        spacing: 20

        Repeater {
            model: root.highlights

            Gauge {
                required property var modelData
                required property int index
                width: (parent.width - 40) / 3
                label: root.kindNames[modelData.kind]
                reading: Math.round(modelData.c) + " °C"
                detail: modelData.device + " · " + modelData.label
                value: modelData.c / 100
                color: [Theme.c.accent, Theme.c.accent2, Theme.c.onAccentContainer][index]
            }
        }
    }

    Card {
        width: parent.width
        title: I18n.tr("Ventiladores")
        icon: "mode_fan"
        subtitle: (root.status?.fans ?? []).length === 0 ? "" : I18n.n(root.status.fans.length, "%1 ventilador", "%1 ventiladores")

        Repeater {
            model: root.status?.fans ?? []

            Column {
                id: fan

                required property var modelData
                width: parent.width
                spacing: 8

                Item {
                    width: parent.width
                    height: name.implicitHeight

                    Text {
                        id: name
                        text: fan.modelData.label
                        color: Theme.c.text
                        font.family: Theme.fontBody
                        font.pixelSize: Theme.pixel ? 22 : 15
                    }

                    Text {
                        anchors.right: parent.right
                        text: fan.modelData.rpm.toLocaleString(I18n.locale, "f", 0) + " rpm" + (fan.modelData.duty >= 0 ? ", " + Math.round(fan.modelData.duty) + " %" : "")
                        color: Theme.c.textDim
                        font.family: Theme.fontBody
                        font.pixelSize: Theme.pixel ? 22 : 15
                    }
                }

                Slider {
                    visible: fan.modelData.duty >= 0
                    width: parent.width
                    value: fan.modelData.duty / 100
                    enabled: false
                    opacity: 1
                }
            }
        }

        Text {
            visible: (root.status?.fans ?? []).length === 0
            width: parent.width
            text: root.status ? I18n.tr("No se encontraron ventiladores con sensor de velocidad.") : ""
            color: Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 22 : 15
            wrapMode: Text.Wrap
        }

        Text {
            visible: !!root.status && !root.status.daemon
            width: parent.width
            text: I18n.tr("Para cambiar las curvas y los modos, elegí Coolers en cactus install (instala CoolerControl).")
            color: Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 20 : 13
            wrapMode: Text.Wrap
        }
    }
}
