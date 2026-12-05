import QtQuick
import qs.theme
import qs.common

// Fila de una lista: una marca a la izquierda (un ícono, o un texto corto
// como un número), título y detalle, y lo que haga falta a la derecha
// (botones, interruptores).
Item {
    id: root

    property string title
    property string detail
    property string icon // nombre de Material Symbols
    property string glyph // texto, si no hay ícono
    property bool highlighted: false
    default property alias trailing: trailingRow.data

    width: parent ? parent.width : 400
    implicitHeight: Math.max(Theme.pixel ? 52 : 56, texts.implicitHeight + 16, trailingRow.implicitHeight)

    Rectangle {
        id: mark
        visible: root.icon !== "" || root.glyph !== ""
        anchors.verticalCenter: parent.verticalCenter
        width: 40
        height: 40
        radius: Theme.radius(20)
        color: root.highlighted ? Theme.c.accent : Theme.c.surfaceHighest
        border.width: Theme.pixel ? Theme.border : 0
        border.color: Theme.c.outline

        Behavior on color {
            ColorAnimation {
                duration: Theme.animMs
            }
        }

        Icon {
            visible: root.icon !== ""
            anchors.centerIn: parent
            name: root.icon
            size: 22
            filled: root.highlighted
            color: root.highlighted ? Theme.c.onAccent : Theme.c.text
        }

        Text {
            visible: root.icon === ""
            anchors.centerIn: parent
            text: root.glyph
            color: root.highlighted ? Theme.c.onAccent : Theme.c.text
            font.family: Theme.fontDisplay
            font.pixelSize: Theme.pixel ? 12 : 16
            font.weight: Font.Bold
        }
    }

    Column {
        id: texts
        anchors.verticalCenter: parent.verticalCenter
        anchors.left: mark.visible ? mark.right : parent.left
        anchors.leftMargin: mark.visible ? 14 : 0
        anchors.right: trailingRow.left
        anchors.rightMargin: 12
        spacing: 2

        Text {
            width: parent.width
            text: root.title
            color: Theme.c.text
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 24 : 16
            font.weight: root.highlighted ? Font.DemiBold : Font.Normal
            elide: Text.ElideRight
        }

        Text {
            visible: root.detail !== ""
            width: parent.width
            text: root.detail
            color: root.highlighted ? Theme.c.accent : Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 20 : 13
            elide: Text.ElideRight
        }
    }

    Row {
        id: trailingRow
        anchors.verticalCenter: parent.verticalCenter
        anchors.right: parent.right
        spacing: 10
    }
}
