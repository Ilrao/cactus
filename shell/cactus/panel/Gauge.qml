import QtQuick
import qs.theme

// Temperatura con indicador: anillo en Material 3 Expressive, bloques en
// Pixel Art. value va de 0 a 1.
Item {
    id: root

    property string label
    property string reading
    property string detail
    property real value: 0
    property color color: Theme.c.accent

    implicitHeight: Theme.pixel ? pixelCol.implicitHeight + 32 : 128

    Rectangle {
        visible: Theme.pixel
        x: Theme.shadowOffset
        y: Theme.shadowOffset
        width: parent.width
        height: parent.height
        color: Theme.c.shadow
    }

    Rectangle {
        anchors.fill: parent
        radius: Theme.radius(28)
        color: Theme.pixel ? Theme.c.bg : Theme.c.surfaceHigh
        border.width: Theme.border
        border.color: Theme.c.outline
    }

    // Material
    Row {
        visible: !Theme.pixel
        anchors.verticalCenter: parent.verticalCenter
        x: 20
        spacing: 20

        Canvas {
            id: ring
            width: 88
            height: 88
            property real value: root.value
            property color fg: root.color
            property color bg: Theme.c.surfaceHighest
            onValueChanged: requestPaint()
            onFgChanged: requestPaint()
            onPaint: {
                const ctx = getContext("2d");
                ctx.reset();
                ctx.lineWidth = 10;
                ctx.lineCap = "round";
                ctx.strokeStyle = bg;
                ctx.beginPath();
                ctx.arc(44, 44, 36, 0, Math.PI * 2);
                ctx.stroke();
                ctx.strokeStyle = fg;
                ctx.beginPath();
                ctx.arc(44, 44, 36, -Math.PI / 2, -Math.PI / 2 + Math.PI * 2 * Math.max(0.02, Math.min(1, value)));
                ctx.stroke();
            }
        }

        Column {
            anchors.verticalCenter: parent.verticalCenter
            spacing: 2

            Text {
                text: root.label
                color: Theme.c.textDim
                font.family: Theme.fontBody
                font.pixelSize: 15
            }

            Text {
                text: root.reading
                color: Theme.c.text
                font.family: Theme.fontDisplay
                font.pixelSize: 34
                font.weight: Font.DemiBold
            }

            Text {
                text: root.detail
                color: Theme.c.textDim
                font.family: Theme.fontBody
                font.pixelSize: 13
                width: root.width - 150
                elide: Text.ElideRight
            }
        }
    }

    // Pixel Art
    Column {
        id: pixelCol
        visible: Theme.pixel
        x: 16
        y: 16
        width: parent.width - 32
        spacing: 8

        Item {
            width: parent.width
            height: big.implicitHeight

            Text {
                anchors.baseline: big.baseline
                text: root.label
                color: Theme.c.text
                font.family: Theme.fontBody
                font.pixelSize: 22
            }

            Text {
                id: big
                anchors.right: parent.right
                text: root.reading
                color: Theme.c.text
                font.family: Theme.fontDisplay
                font.pixelSize: 18
            }
        }

        Row {
            spacing: 3

            Repeater {
                model: 10

                Rectangle {
                    required property int index
                    width: (pixelCol.width - 27) / 10
                    height: 16
                    color: index < Math.round(root.value * 10) ? root.color : Theme.c.surfaceHighest
                }
            }
        }

        Text {
            width: parent.width
            text: root.detail
            color: Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: 20
            elide: Text.ElideRight
        }
    }
}
