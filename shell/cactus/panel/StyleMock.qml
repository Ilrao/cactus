import QtQuick

// Miniatura de un estilo con los colores de una paleta: una ventana, el
// dock y un botón, redondeados (Material) o en bloques (Pixel Art).
Rectangle {
    id: root

    property bool pixelStyle: false
    property var r: ({})

    radius: pixelStyle ? 0 : 22
    color: r.bg ?? "black"
    clip: true

    // Material: forma del fondo.
    Rectangle {
        visible: !root.pixelStyle
        x: -30
        y: -40
        width: 180
        height: 160
        radius: 80
        color: root.r.decor2 ?? "transparent"
    }

    // Pixel Art: horizonte y un cactus.
    Rectangle {
        visible: root.pixelStyle
        y: root.height - 36
        width: root.width
        height: 36
        color: root.r.decor ?? "transparent"
    }

    Item {
        visible: root.pixelStyle
        x: root.width - 78
        y: root.height - 76

        Rectangle { x: 12; width: 12; height: 56; color: root.r.accent ?? "green" }
        Rectangle { x: 0; y: 18; width: 6; height: 20; color: root.r.accent ?? "green" }
        Rectangle { x: 0; y: 32; width: 12; height: 6; color: root.r.accent ?? "green" }
        Rectangle { x: 30; y: 8; width: 6; height: 22; color: root.r.accent ?? "green" }
        Rectangle { x: 24; y: 24; width: 12; height: 6; color: root.r.accent ?? "green" }
    }

    // Ventana.
    Rectangle {
        visible: root.pixelStyle
        x: 28 + 5
        y: 24 + 5
        width: 190
        height: 50
        color: root.r.shadow ?? "black"
    }

    Rectangle {
        x: 24
        y: 24
        width: 190
        height: 50
        radius: root.pixelStyle ? 0 : 20
        color: root.pixelStyle ? (root.r.surface ?? "gray") : (root.r.surfaceHigh ?? "gray")
        border.width: root.pixelStyle ? 3 : 0
        border.color: root.r.outline ?? "black"

        Rectangle {
            x: 12
            anchors.verticalCenter: parent.verticalCenter
            width: 28
            height: 28
            radius: root.pixelStyle ? 0 : 10
            color: root.r.accent ?? "green"
        }

        Rectangle {
            x: 52
            y: 14
            width: 110
            height: 8
            radius: root.pixelStyle ? 0 : 4
            color: root.r.text ?? "white"
        }

        Rectangle {
            x: 52
            y: 28
            width: 76
            height: 8
            radius: root.pixelStyle ? 0 : 4
            color: root.r.outline ?? "gray"
        }
    }

    // Dock.
    Rectangle {
        x: 100
        y: root.height - 52
        width: dockRow.width + 16
        height: 44
        radius: root.pixelStyle ? 0 : 22
        color: root.pixelStyle ? (root.r.surface ?? "gray") : (root.r.surface ?? "gray")
        border.width: root.pixelStyle ? 3 : 0
        border.color: root.r.outline ?? "black"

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
                    radius: root.pixelStyle ? 0 : (index === 0 ? 14 : 10)
                    color: index === 0 ? (root.r.accentContainer ?? "green") : (index === 3 ? (root.r.accent2 ?? "pink") : (root.r.surfaceHighest ?? "gray"))
                }
            }
        }
    }

    // Botón.
    Rectangle {
        visible: !root.pixelStyle
        anchors.right: parent.right
        anchors.rightMargin: 20
        y: 30
        width: 100
        height: 40
        radius: 20
        color: root.r.accent ?? "green"
    }
}
