import QtQuick
import Quickshell
import Quickshell.Io
import qs.theme
import qs.common

// Brillo (brightnessctl) y monitores (niri msg outputs).
Page {
    id: root

    title: "Pantalla"
    subtitle: "Brillo y monitores"

    property bool hasBacklight: false
    property real brightness: 0
    property var outputs: []

    // brightnessctl -m: "dispositivo,clase,actual,porcentaje,máximo".
    Process {
        id: readBrightness
        command: ["brightnessctl", "-m", "-c", "backlight", "info"]
        running: true
        stdout: StdioCollector {
            onStreamFinished: {
                const f = text.trim().split(",");
                root.hasBacklight = f.length >= 5 && f[1] === "backlight";
                if (root.hasBacklight)
                    root.brightness = Number(f[2]) / Number(f[4]);
            }
        }
    }

    // El brillo se manda como mucho cada 80 ms mientras se arrastra.
    property real pendingBrightness: -1
    Timer {
        id: brightnessThrottle
        interval: 80
        onTriggered: {
            if (root.pendingBrightness < 0)
                return;
            const pct = Math.max(1, Math.round(root.pendingBrightness * 100));
            Quickshell.execDetached(["brightnessctl", "-q", "-c", "backlight", "set", pct + "%"]);
            root.pendingBrightness = -1;
        }
    }

    Process {
        id: readOutputs
        command: ["niri", "msg", "--json", "outputs"]
        running: true
        stdout: StdioCollector {
            onStreamFinished: {
                try {
                    const all = JSON.parse(text);
                    root.outputs = Object.values(all).sort((a, b) => a.name.localeCompare(b.name));
                } catch (e) {
                    root.outputs = [];
                }
            }
        }
    }

    function describe(o) {
        if (o.current_mode === null || o.current_mode === undefined)
            return "Apagado";
        const m = o.modes[o.current_mode];
        return m.width + " × " + m.height + " a " + Math.round(m.refresh_rate / 1000) + " Hz";
    }

    function setScale(o, scale) {
        Quickshell.execDetached(["niri", "msg", "output", o.name, "scale", String(scale)]);
        rescan.restart();
    }

    Timer {
        id: rescan
        interval: 400
        onTriggered: readOutputs.running = true
    }

    Card {
        width: parent.width
        title: "Brillo"
        subtitle: root.hasBacklight ? Math.round(root.brightness * 100) + " %" : ""

        Slider {
            visible: root.hasBacklight
            width: parent.width
            value: root.brightness
            onMoved: v => {
                root.brightness = v;
                root.pendingBrightness = v;
                if (!brightnessThrottle.running)
                    brightnessThrottle.start();
            }
        }

        Text {
            visible: !root.hasBacklight
            width: parent.width
            text: "Este monitor no deja cambiar el brillo desde la compu: usá sus botones."
            color: Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 22 : 15
            wrapMode: Text.Wrap
        }
    }

    Card {
        width: parent.width
        title: "Monitores"
        subtitle: "La escala vuelve a la de la configuración al reiniciar Niri"

        Repeater {
            model: root.outputs

            Column {
                id: output

                required property var modelData
                width: parent.width
                spacing: 10

                ItemRow {
                    width: parent.width
                    glyph: output.modelData.name.charAt(0).toUpperCase()
                    title: [output.modelData.make, output.modelData.model].filter(s => s && s !== "Unknown").join(" ") || output.modelData.name
                    detail: output.modelData.name + " · " + root.describe(output.modelData)
                    highlighted: output.modelData.logical !== null && output.modelData.logical !== undefined
                }

                Row {
                    visible: !!output.modelData.logical
                    spacing: 16

                    Text {
                        anchors.verticalCenter: parent.verticalCenter
                        text: "Escala"
                        color: Theme.c.textDim
                        font.family: Theme.fontBody
                        font.pixelSize: Theme.pixel ? 22 : 15
                    }

                    Segmented {
                        options: [1, 1.25, 1.5, 1.75, 2].map(s => ({
                                    id: s,
                                    label: String(s).replace(".", ",") + "×"
                                }))
                        current: output.modelData.logical ? output.modelData.logical.scale : 1
                        onPicked: id => root.setScale(output.modelData, id)
                    }
                }
            }
        }

        Text {
            visible: root.outputs.length === 0
            text: "No se pudo consultar a Niri."
            color: Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 22 : 15
        }
    }
}
