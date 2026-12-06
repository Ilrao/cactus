import QtQuick

// Miniatura de un estilo con los colores de una paleta. kind: "m3" (una
// ventana, el dock y un botón redondeados), "pixel" (en bloques, con un
// cactus), "bento" (tiles de distintos tamaños) o "brutal" (bloques con
// borde grueso, sombra dura y un sticker).
Rectangle {
    id: root

    property string kind: "m3"
    // Compatibilidad: pixelStyle: true es kind "pixel".
    property bool pixelStyle: false
    property var r: ({})

    readonly property string look: root.pixelStyle ? "pixel" : root.kind
    readonly property bool square: root.look === "pixel" || root.look === "brutal"
    readonly property color ink: root.look === "brutal" ? (root.r.text ?? "black") : (root.r.outline ?? "black")
    readonly property color hardShadow: root.look === "brutal" ? (root.r.text ?? "black") : (root.r.shadow ?? "black")

    radius: root.square ? 0 : 22
    color: root.r.bg ?? "black"
    clip: true

    // ---- Material: forma del fondo, ventana, dock y botón ----
    Rectangle {
        visible: root.look === "m3"
        x: -30
        y: -40
        width: 180
        height: 160
        radius: 80
        color: root.r.decor2 ?? "transparent"
    }

    // ---- Pixel Art: horizonte y un cactus ----
    Rectangle {
        visible: root.look === "pixel"
        y: root.height - 36
        width: root.width
        height: 36
        color: root.r.decor ?? "transparent"
    }

    Item {
        visible: root.look === "pixel"
        x: root.width - 78
        y: root.height - 76

        Rectangle { x: 12; width: 12; height: 56; color: root.r.accent ?? "green" }
        Rectangle { x: 0; y: 18; width: 6; height: 20; color: root.r.accent ?? "green" }
        Rectangle { x: 0; y: 32; width: 12; height: 6; color: root.r.accent ?? "green" }
        Rectangle { x: 30; y: 8; width: 6; height: 22; color: root.r.accent ?? "green" }
        Rectangle { x: 24; y: 24; width: 12; height: 6; color: root.r.accent ?? "green" }
    }

    // Ventana (Material, Pixel Art y Neobrutalismo).
    Rectangle {
        visible: root.square
        x: 24 + (root.look === "brutal" ? 6 : 5)
        y: 24 + (root.look === "brutal" ? 6 : 5)
        width: 190
        height: 50
        color: root.hardShadow
    }

    Rectangle {
        visible: root.look !== "bento"
        x: 24
        y: 24
        width: 190
        height: 50
        radius: root.square ? 0 : 20
        color: root.look === "brutal" ? (root.r.accentContainer ?? "lime") : (root.square ? (root.r.surface ?? "gray") : (root.r.surfaceHigh ?? "gray"))
        border.width: root.square ? 3 : 0
        border.color: root.ink

        Rectangle {
            x: 12
            anchors.verticalCenter: parent.verticalCenter
            width: 28
            height: 28
            radius: root.square ? 0 : 10
            color: root.r.accent ?? "green"
        }

        Rectangle {
            x: 52
            y: 14
            width: 110
            height: 8
            radius: root.square ? 0 : 4
            color: root.r.text ?? "white"
        }

        Rectangle {
            x: 52
            y: 28
            width: 76
            height: 8
            radius: root.square ? 0 : 4
            color: root.look === "brutal" ? (root.r.text ?? "black") : (root.r.outline ?? "gray")
        }
    }

    // Dock.
    Rectangle {
        visible: root.look !== "bento"
        x: 100 + (root.look === "brutal" ? 5 : 0)
        y: root.height - 52 + (root.look === "brutal" ? 5 : 0)
        width: dockRow.width + 16
        height: 44
        color: root.hardShadow
        opacity: root.look === "brutal" ? 1 : 0
    }

    Rectangle {
        visible: root.look !== "bento"
        x: 100
        y: root.height - 52
        width: dockRow.width + 16
        height: 44
        radius: root.square ? 0 : 22
        color: root.r.surface ?? "gray"
        border.width: root.square ? 3 : 0
        border.color: root.ink

        Row {
            id: dockRow
            anchors.centerIn: parent
            spacing: 8

            Repeater {
                model: 4

                Rectangle {
                    required property int index
                    width: 28
                    height: 28
                    radius: root.square ? 0 : (index === 0 ? 14 : 10)
                    color: index === 0 ? (root.r.accentContainer ?? "green") : (index === 3 ? (root.r.accent2 ?? "pink") : (root.r.surfaceHighest ?? "gray"))
                    border.width: root.look === "brutal" ? 2 : 0
                    border.color: root.ink
                }
            }
        }
    }

    // Botón (Material).
    Rectangle {
        visible: root.look === "m3"
        anchors.right: parent.right
        anchors.rightMargin: 20
        y: 30
        width: 100
        height: 40
        radius: 20
        color: root.r.accent ?? "green"
    }

    // Sticker (Neobrutalismo).
    Rectangle {
        visible: root.look === "brutal"
        anchors.right: parent.right
        anchors.rightMargin: 22
        y: 26
        width: 58
        height: 58
        rotation: 10
        color: root.r.accent2 ?? "pink"
        border.width: 3
        border.color: root.ink

        Rectangle {
            anchors.centerIn: parent
            width: 26
            height: 8
            color: root.ink
        }
    }

    // ---- Bento: tiles de distintos tamaños ----
    Grid {
        visible: root.look === "bento"
        x: 14
        y: 14
        columns: 1

        Item {
            width: root.width - 28
            height: root.height - 28

            // Uno grande, dos medianos y tres chicos.
            Rectangle {
                width: parent.width * 0.38
                height: parent.height
                radius: 16
                color: root.r.accent ?? "green"

                Rectangle {
                    x: 12
                    y: parent.height - 30
                    width: parent.width * 0.6
                    height: 14
                    radius: 7
                    color: root.r.onAccent ?? "black"
                    opacity: 0.6
                }
            }

            Rectangle {
                x: parent.width * 0.38 + 8
                width: parent.width * 0.62 - 8
                height: parent.height * 0.5 - 4
                radius: 16
                color: root.r.surfaceHigh ?? "gray"
                border.width: 1
                border.color: root.r.surfaceHighest ?? "gray"

                Rectangle {
                    x: 10
                    anchors.verticalCenter: parent.verticalCenter
                    width: 40
                    height: 40
                    radius: 12
                    color: root.r.accent2 ?? "pink"
                }

                Rectangle {
                    x: 60
                    y: parent.height / 2 - 10
                    width: parent.width - 80
                    height: 8
                    radius: 4
                    color: root.r.text ?? "white"
                }

                Rectangle {
                    x: 60
                    y: parent.height / 2 + 4
                    width: (parent.width - 80) * 0.6
                    height: 8
                    radius: 4
                    color: root.r.outline ?? "gray"
                }
            }

            Repeater {
                model: 3

                Rectangle {
                    required property int index
                    readonly property real w: (parent.width * 0.62 - 8 - 16) / 3
                    x: parent.width * 0.38 + 8 + index * (w + 8)
                    y: parent.height * 0.5 + 4
                    width: w
                    height: parent.height * 0.5 - 4
                    radius: 16
                    color: index === 0 ? (root.r.accentContainer ?? "green") : (root.r.surfaceHigh ?? "gray")
                    border.width: index === 0 ? 0 : 1
                    border.color: root.r.surfaceHighest ?? "gray"

                    Rectangle {
                        x: 8
                        y: 8
                        width: 18
                        height: 18
                        radius: 9
                        color: index === 0 ? (root.r.onAccentContainer ?? "white") : (root.r.surfaceHighest ?? "gray")
                    }
                }
            }
        }
    }
}
