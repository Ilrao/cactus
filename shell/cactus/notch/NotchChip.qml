import QtQuick
import qs.theme
import qs.common

// Un botón chico dentro del notch (fondo oscuro también con paletas
// claras): relleno con el acento (filled) o del color de las filas.
Rectangle {
    id: root

    property string text
    property string icon
    property bool filled: false
    property bool enabled: true
    signal clicked

    implicitWidth: row.implicitWidth + (Theme.hard ? 22 : 28)
    implicitHeight: Theme.hard ? 36 : 36
    radius: Theme.radius(18)
    opacity: root.enabled ? 1 : 0.5
    color: root.filled ? (area.containsMouse ? Qt.lighter(Theme.notchAccent, 1.08) : Theme.notchAccent) : (area.containsMouse ? Theme.notchTrack : Theme.notchRaised)
    border.width: Theme.hard ? 3 : 0
    border.color: Theme.c.shadow

    Row {
        id: row
        anchors.centerIn: parent
        spacing: 6

        Icon {
            visible: root.icon !== ""
            anchors.verticalCenter: parent.verticalCenter
            name: root.icon
            size: Theme.hard ? 18 : 17
            color: root.filled ? Theme.notchOnAccent : Theme.notchFg
        }

        Text {
            anchors.verticalCenter: parent.verticalCenter
            text: root.text
            color: root.filled ? Theme.notchOnAccent : Theme.notchFg
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 19 : 13
            font.weight: Font.DemiBold
        }
    }

    MouseArea {
        id: area
        anchors.fill: parent
        enabled: root.enabled
        hoverEnabled: true
        cursorShape: Qt.PointingHandCursor
        onClicked: root.clicked()
    }
}
