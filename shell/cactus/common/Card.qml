import QtQuick
import qs.theme

// Tarjeta con título opcional (y un ícono al lado). El contenido va en una
// columna.
Item {
    id: root

    property string title
    property string subtitle
    property string icon // nombre de Material Symbols
    default property alias content: column.data
    property int padding: Theme.pixel ? 18 : 20
    property alias spacing: column.spacing

    implicitHeight: column.implicitHeight + padding * 2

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

    Column {
        id: column

        x: root.padding
        y: root.padding
        width: root.width - root.padding * 2
        spacing: 14

        Row {
            visible: root.title !== ""
            width: parent.width
            spacing: 12

            Icon {
                visible: root.icon !== ""
                anchors.verticalCenter: parent.verticalCenter
                anchors.verticalCenterOffset: Theme.pixel ? 0 : -3
                name: root.icon
                size: 22
                color: Theme.c.accent
            }

            Text {
                text: root.title
                color: Theme.c.text
                font.family: Theme.pixel ? Theme.fontDisplay : Theme.fontBody
                font.pixelSize: Theme.pixel ? 12 : 19
                font.weight: Font.DemiBold
                anchors.baseline: sub.baseline
            }

            Text {
                id: sub
                text: root.subtitle
                color: Theme.c.textDim
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 20 : 13
            }
        }
    }
}
