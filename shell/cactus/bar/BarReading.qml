import QtQuick
import qs.theme
import qs.common

// Un dato de la barra: ícono y, si hay, un texto al lado. Clic y rueda los
// maneja quien lo usa.
Item {
    id: reading

    property string icon
    property string label
    property color tint: Theme.c.text
    property int maxWidth: 160
    signal clicked
    signal wheel(var event)

    implicitWidth: line.implicitWidth
    implicitHeight: Math.max(line.implicitHeight, 24)

    Row {
        id: line
        anchors.verticalCenter: parent.verticalCenter
        spacing: 6

        Icon {
            anchors.verticalCenter: parent.verticalCenter
            name: reading.icon
            size: Theme.pixel ? 20 : 18
            color: reading.tint
        }

        Text {
            visible: reading.label !== ""
            anchors.verticalCenter: parent.verticalCenter
            text: reading.label
            color: reading.tint
            font.family: Theme.fontBody
            font.pixelSize: Theme.fontSize
            width: Math.min(implicitWidth, reading.maxWidth)
            elide: Text.ElideRight
        }
    }

    MouseArea {
        anchors.fill: parent
        anchors.margins: -8
        cursorShape: Qt.PointingHandCursor
        onClicked: reading.clicked()
        onWheel: event => reading.wheel(event)
    }
}
