import QtQuick
import qs.theme

// Una opción dentro de una tarjeta (sin tarjeta propia): nombre y
// descripción a la izquierda y el control a la derecha.
Item {
    id: root

    property string title
    property string description
    default property alias control: slot.data

    width: parent ? parent.width : 600
    implicitHeight: Math.max(texts.implicitHeight, slot.childrenRect.height) + 12

    Column {
        id: texts
        anchors.left: parent.left
        anchors.right: slot.left
        anchors.rightMargin: 16
        anchors.verticalCenter: parent.verticalCenter
        spacing: 2

        Text {
            width: parent.width
            text: root.title
            color: Theme.c.text
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 21 : 14
            wrapMode: Text.Wrap
        }

        Text {
            visible: root.description !== ""
            width: parent.width
            text: root.description
            color: Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 18 : 12
            wrapMode: Text.Wrap
        }
    }

    Item {
        id: slot
        anchors.right: parent.right
        anchors.verticalCenter: parent.verticalCenter
        width: childrenRect.width
        height: childrenRect.height
    }
}
