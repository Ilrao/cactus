import QtQuick
import qs.theme
import qs.common

// Una opción en su propia tarjeta: ícono, título y descripción a la
// izquierda, y el control (interruptor, botones) a la derecha. Si el
// control no entra al lado, baja a un renglón propio.
Item {
    id: root

    property string icon // nombre de Material Symbols
    property string title
    property string description
    default property alias control: slot.data

    readonly property int padding: Theme.pixel ? 16 : 18
    // El control baja si deja menos de 220 px para el texto.
    readonly property bool stacked: slot.childrenRect.width > width - padding * 2 - 40 - 14 - 220 - 16

    width: parent ? parent.width : 600
    implicitHeight: Math.max(Theme.pixel ? 68 : 72, (stacked ? texts.implicitHeight + slot.childrenRect.height + 12 : Math.max(texts.implicitHeight, slot.childrenRect.height)) + padding * 2)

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
        radius: Theme.radius(20)
        color: Theme.pixel ? Theme.c.bg : Theme.c.surfaceHigh
        border.width: Theme.border
        border.color: Theme.c.outline
    }

    Rectangle {
        id: tile
        x: root.padding
        y: root.stacked ? root.padding : (root.height - height) / 2
        width: 40
        height: 40
        radius: Theme.radius(12)
        color: Theme.c.surfaceHighest
        border.width: Theme.pixel ? Theme.border : 0
        border.color: Theme.c.outline

        Icon {
            anchors.centerIn: parent
            name: root.icon
            size: 22
            color: Theme.c.accent
        }
    }

    Column {
        id: texts
        anchors.left: tile.right
        anchors.leftMargin: 14
        anchors.right: root.stacked ? parent.right : slot.left
        anchors.rightMargin: 16
        y: root.stacked ? root.padding : (root.height - implicitHeight) / 2
        spacing: 2

        Text {
            width: parent.width
            text: root.title
            color: Theme.c.text
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 24 : 16
            font.weight: Font.Medium
            wrapMode: Text.Wrap
        }

        Text {
            visible: root.description !== ""
            width: parent.width
            text: root.description
            color: Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 20 : 13
            wrapMode: Text.Wrap
        }
    }

    Item {
        id: slot
        width: childrenRect.width
        height: childrenRect.height
        x: root.stacked ? tile.x + tile.width + 14 : root.width - root.padding - width
        y: root.stacked ? texts.y + texts.implicitHeight + 12 : (root.height - height) / 2
    }
}
