import QtQuick
import qs.theme

// Botón de texto. filled: relleno con el color de acento; si no, con borde.
Item {
    id: root

    property string text
    property bool filled: false
    property bool enabled: true
    signal clicked

    implicitWidth: label.implicitWidth + (Theme.pixel ? 28 : 36)
    implicitHeight: Theme.pixel ? 38 : 40
    opacity: enabled ? 1 : 0.4

    Rectangle {
        visible: Theme.pixel
        x: 4
        y: 4
        width: parent.width
        height: parent.height
        color: Theme.c.shadow
    }

    Rectangle {
        anchors.fill: parent
        radius: Theme.radius(height / 2)
        color: root.filled ? Theme.c.accent : (Theme.pixel ? Theme.c.surfaceHighest : "transparent")
        border.width: Theme.pixel ? Theme.border : (root.filled ? 0 : 1)
        border.color: Theme.c.outline
    }

    Text {
        id: label
        anchors.centerIn: parent
        text: root.text
        color: root.filled ? Theme.c.onAccent : (Theme.pixel ? Theme.c.text : Theme.c.accent)
        font.family: Theme.fontBody
        font.pixelSize: Theme.pixel ? 21 : 14
        font.weight: Font.DemiBold
    }

    MouseArea {
        anchors.fill: parent
        enabled: root.enabled
        cursorShape: Qt.PointingHandCursor
        onClicked: root.clicked()
    }
}
