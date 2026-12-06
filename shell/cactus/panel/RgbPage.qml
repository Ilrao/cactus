import QtQuick
import Quickshell.Io
import qs.theme
import qs.config
import qs.common

// Luces RGB con OpenRGB: efecto y color, o seguir el color del tema.
Page {
    id: root

    property var status: null
    property string message: ""
    property bool messageIsError: false

    title: "RGB"
    subtitle: !status ? I18n.tr("Buscando dispositivos…") : (!status.installed ? I18n.tr("OpenRGB no está instalado") : (status.devices.length === 0 ? I18n.tr("No se encontraron dispositivos") : I18n.n(status.devices.length, "%1 dispositivo", "%1 dispositivos")))

    readonly property var presets: ["FFFFFF", "FFB4AB", "E6C97A", "9DD59A", "A0D6C8", "9CC9E8", "B39DFF", "FFB1C8"]

    Process {
        id: reader
        command: [Config.cactus, "rgb", "status", "--json"]
        running: true
        stdout: StdioCollector {
            onStreamFinished: {
                try {
                    root.status = JSON.parse(text);
                } catch (e) {}
            }
        }
    }

    Process {
        id: applier
        stderr: StdioCollector {
            id: applyErr
        }
        onExited: code => {
            const warn = applyErr.text.trim();
            root.messageIsError = code !== 0;
            root.message = code !== 0 ? (warn || I18n.tr("OpenRGB no pudo aplicar el cambio.")) : (warn ? I18n.tr("Algunos dispositivos no tienen ese efecto.") : I18n.tr("Listo."));
        }
    }

    function apply(args, effect, color, follow) {
        root.status = Object.assign({}, root.status, {
            effect: effect,
            color: color,
            followTheme: follow
        });
        root.message = I18n.tr("Aplicando…");
        root.messageIsError = false;
        applier.command = [Config.cactus, "rgb"].concat(args);
        applier.running = true;
    }

    readonly property bool installed: status?.installed ?? false
    readonly property string effect: status?.effect ?? "static"
    readonly property bool usesColor: effect === "static" || effect === "breathing"
    readonly property string themeColor: String(Theme.c.accent).replace("#", "").toUpperCase()

    Text {
        visible: !!root.status && !root.installed
        width: parent.width
        text: I18n.tr("Para manejar las luces, elegí RGB en cactus install (instala OpenRGB y activa su servicio).")
        color: Theme.c.textDim
        font.family: Theme.fontBody
        font.pixelSize: Theme.pixel ? 22 : 15
        wrapMode: Text.Wrap
    }

    Card {
        visible: root.installed
        width: parent.width
        title: I18n.tr("Efecto")
        icon: "auto_awesome"

        Segmented {
            options: [
                {
                    id: "static",
                    label: I18n.tr("Fijo")
                },
                {
                    id: "breathing",
                    label: I18n.tr("Respiración")
                },
                {
                    id: "spectrum",
                    label: I18n.tr("Arcoíris")
                },
                {
                    id: "off",
                    label: I18n.tr("Apagado")
                }
            ]
            current: root.effect
            // Sin color: se mantiene el elegido (o el del tema).
            onPicked: id => root.apply(["set", id], id, root.status.color, root.status.followTheme)
        }
    }

    Card {
        visible: root.installed
        width: parent.width
        title: I18n.tr("Color")
        icon: "colorize"
        subtitle: root.status?.followTheme ? I18n.tr("Sigue el color del tema") : ""
        opacity: root.usesColor ? 1 : 0.4

        Row {
            spacing: Theme.pixel ? 10 : 8

            // "Tema": el color de acento de la paleta, y cambia con ella.
            Item {
                width: themeChip.implicitWidth + 32
                height: 48

                Rectangle {
                    visible: Theme.hard
                    x: 4
                    y: 4
                    width: parent.width
                    height: parent.height
                    color: Theme.c.shadow
                }

                Rectangle {
                    anchors.fill: parent
                    radius: Theme.radius(24)
                    color: root.status?.followTheme ? Theme.c.accent : Theme.c.surfaceHighest
                    border.width: Theme.border
                    border.color: Theme.c.outline
                }

                Text {
                    id: themeChip
                    anchors.centerIn: parent
                    text: I18n.tr("Seguir el tema")
                    color: root.status?.followTheme ? Theme.c.onAccent : Theme.c.text
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 22 : 15
                    font.weight: Font.DemiBold
                }

                MouseArea {
                    anchors.fill: parent
                    enabled: root.usesColor
                    cursorShape: Qt.PointingHandCursor
                    onClicked: root.apply(["theme"], root.effect, root.themeColor, true)
                }
            }

            Repeater {
                model: root.presets

                Rectangle {
                    required property string modelData
                    readonly property bool active: !root.status?.followTheme && root.status?.color === modelData

                    width: 48
                    height: 48
                    radius: Theme.radius(active ? 16 : 24)
                    color: "#" + modelData
                    border.width: active ? 4 : Theme.border
                    border.color: active ? Theme.c.text : Theme.c.outline

                    Behavior on radius {
                        NumberAnimation {
                            duration: Theme.animMs
                        }
                    }

                    MouseArea {
                        anchors.fill: parent
                        enabled: root.usesColor
                        cursorShape: Qt.PointingHandCursor
                        onClicked: root.apply(["set", root.effect, parent.modelData], root.effect, parent.modelData, false)
                    }
                }
            }
        }

        Text {
            visible: root.message !== ""
            text: root.message
            color: root.messageIsError ? Theme.c.accent2 : Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 20 : 13
        }
    }

    Card {
        visible: root.installed && (root.status?.devices ?? []).length > 0
        width: parent.width
        title: I18n.tr("Dispositivos")
        icon: "memory"

        Repeater {
            model: root.status?.devices ?? []

            ItemRow {
                required property var modelData
                width: parent.width
                glyph: String(index + 1)
                required property int index
                title: modelData
            }
        }
    }
}
