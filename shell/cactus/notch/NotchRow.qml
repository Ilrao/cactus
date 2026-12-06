import QtQuick
import qs.theme
import qs.common

// Una fila de los paneles del notch: ícono, nombre y un dato a la derecha.
// La elegida (la red o el dispositivo conectado) va resaltada.
Rectangle {
    id: root

    property string icon
    property string label
    property string detail
    property bool highlighted: false
    signal clicked

    width: parent ? parent.width : 300
    height: 40
    radius: Theme.radius(14)
    color: root.highlighted ? Theme.notchActive : (area.containsMouse ? Theme.notchRaised : "transparent")

    Icon {
        id: glyph
        anchors.verticalCenter: parent.verticalCenter
        x: 12
        name: root.icon
        size: 18
        color: root.highlighted ? Theme.notchAccent : Theme.notchFg
    }

    Text {
        anchors.verticalCenter: parent.verticalCenter
        anchors.left: glyph.right
        anchors.leftMargin: 12
        anchors.right: meta.left
        anchors.rightMargin: 8
        elide: Text.ElideRight
        text: root.label
        color: root.highlighted ? Theme.notchAccent : Theme.notchFg
        font.family: Theme.fontBody
        font.pixelSize: Theme.pixel ? 19 : 13
        font.weight: root.highlighted ? Font.Medium : Font.Normal
    }

    Text {
        id: meta
        anchors.verticalCenter: parent.verticalCenter
        anchors.right: parent.right
        anchors.rightMargin: 12
        text: root.detail
        color: Theme.notchFgDim
        font.family: Theme.fontBody
        font.pixelSize: Theme.pixel ? 16 : 11
    }

    MouseArea {
        id: area
        anchors.fill: parent
        hoverEnabled: true
        cursorShape: Qt.PointingHandCursor
        onClicked: root.clicked()
    }
}
