import QtQuick
import qs.theme
import qs.common

// Un botón de la barra del selector de capturas: ícono y texto opcional.
// active lo pinta con el contenedor de acento (el elegido de su grupo).
Item {
    id: root

    property string icon
    property string label
    property bool active: false
    // Texto para el lector de pantalla y el globito, en los de solo ícono.
    property string hint: root.label
    signal clicked

    implicitHeight: Theme.hard ? 40 : 44
    implicitWidth: root.label !== "" ? row.implicitWidth + (Theme.hard ? 20 : 26) : implicitHeight

    Accessible.role: Accessible.Button
    Accessible.name: root.hint
    Accessible.checked: root.active

    Rectangle {
        anchors.fill: parent
        radius: Theme.radius(height / 2)
        color: root.active ? Theme.c.accentContainer : (area.containsMouse ? Theme.c.surfaceHighest : "transparent")
        border.width: Theme.hard && root.active ? 2 : 0
        border.color: Theme.c.outline

        Behavior on color {
            ColorAnimation {
                duration: Theme.animMs / 2
            }
        }
    }

    Row {
        id: row
        anchors.centerIn: parent
        spacing: 6

        Icon {
            anchors.verticalCenter: parent.verticalCenter
            name: root.icon
            size: 20
            filled: root.active
            color: root.active ? Theme.c.onAccentContainer : (area.containsMouse ? Theme.c.text : Theme.c.textDim)
        }

        Text {
            visible: root.label !== ""
            anchors.verticalCenter: parent.verticalCenter
            text: root.label
            color: root.active ? Theme.c.onAccentContainer : (area.containsMouse ? Theme.c.text : Theme.c.textDim)
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 18 : 13
            font.weight: Font.Medium
        }
    }

    MouseArea {
        id: area
        anchors.fill: parent
        hoverEnabled: true
        cursorShape: Qt.PointingHandCursor
        onClicked: root.clicked()
    }
}
