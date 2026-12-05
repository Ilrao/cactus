import QtQuick
import qs.theme

// El botón de abajo de los paneles del notch ("Configuración de red").
Rectangle {
    id: root

    property string text
    signal clicked

    width: parent ? parent.width : 300
    height: 40
    radius: Theme.radius(20)
    color: area.containsMouse ? Theme.notchTrack : Theme.notchRaised

    Text {
        anchors.centerIn: parent
        text: root.text
        color: Theme.notchFg
        font.family: Theme.fontBody
        font.pixelSize: Theme.pixel ? 19 : 13
        font.weight: Font.Medium
    }

    MouseArea {
        id: area
        anchors.fill: parent
        hoverEnabled: true
        cursorShape: Qt.PointingHandCursor
        onClicked: root.clicked()
    }
}
