import QtQuick
import qs.theme

// Renglón de una opción: nombre a la izquierda y el control a la derecha.
Item {
    id: root

    property string label
    property string hint
    default property alias control: slot.data

    width: parent ? parent.width : 600
    implicitHeight: Math.max(labels.implicitHeight, slot.childrenRect.height)

    Column {
        id: labels
        width: Theme.pixel ? 190 : 170
        anchors.top: parent.top
        anchors.topMargin: Theme.pixel ? 6 : 8
        spacing: 2

        Text {
            width: parent.width
            text: root.label
            color: Theme.c.text
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 22 : 15
            font.weight: Font.Medium
            wrapMode: Text.Wrap
        }

        Text {
            visible: root.hint !== ""
            width: parent.width
            text: root.hint
            color: Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 18 : 12
            wrapMode: Text.Wrap
        }
    }

    Item {
        id: slot
        anchors.left: labels.right
        anchors.leftMargin: 16
        anchors.right: parent.right
        height: childrenRect.height
    }
}
