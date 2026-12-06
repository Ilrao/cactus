import QtQuick
import qs.theme
import qs.common

// Pantalla de inicio: el usuario con el que se entra, con flechas para
// pasar al anterior o al siguiente (también con las flechas arriba y abajo
// del teclado, en GreeterWindow).
Row {
    id: root

    property var auth

    spacing: 10

    component Arrow: Rectangle {
        id: arrow

        property string icon
        property int step

        anchors.verticalCenter: parent ? parent.verticalCenter : undefined
        width: 36
        height: 36
        radius: Theme.radius(18)
        color: area.containsMouse ? Theme.c.surfaceHigh : "transparent"
        border.width: Theme.hard ? 2 : 0
        border.color: Theme.c.outline

        Icon {
            anchors.centerIn: parent
            name: arrow.icon
            size: 22
            color: Theme.c.text
        }

        MouseArea {
            id: area
            anchors.fill: parent
            hoverEnabled: true
            cursorShape: Qt.PointingHandCursor
            onClicked: root.auth.switchUser(arrow.step)
        }
    }

    Arrow {
        icon: "chevron_left"
        step: -1
    }

    Icon {
        anchors.verticalCenter: parent.verticalCenter
        name: "group"
        size: 20
        color: Theme.c.textDim
    }

    Text {
        anchors.verticalCenter: parent.verticalCenter
        text: I18n.tr("Cambiar de usuario (%1 de %2)").arg((root.auth.userIndex ?? 0) + 1).arg((root.auth.users ?? []).length)
        color: Theme.c.textDim
        font.family: Theme.fontBody
        font.pixelSize: Theme.pixel ? 20 : 14
    }

    Arrow {
        icon: "chevron_right"
        step: 1
    }
}
