import QtQuick
import qs.theme

// Botón de texto, con ícono opcional. filled: relleno con el color de
// acento; si no, con borde. Al pasar el mouse se aclara; al apretarlo, en
// Material se achica un poco y en Pixel Art se hunde sobre su sombra.
Item {
    id: root

    property string text
    property string icon // nombre de Material Symbols
    property bool filled: false
    property bool enabled: true
    signal clicked

    implicitWidth: content.implicitWidth + (Theme.pixel ? 28 : 36)
    implicitHeight: Theme.pixel ? 38 : 40
    opacity: enabled ? 1 : 0.4

    readonly property bool pressed: area.pressed && root.enabled
    readonly property color ink: root.filled ? Theme.c.onAccent : (Theme.pixel ? Theme.c.text : Theme.c.accent)

    Rectangle {
        visible: Theme.pixel
        x: 4
        y: 4
        width: parent.width
        height: parent.height
        color: Theme.c.shadow
    }

    Item {
        id: face

        width: parent.width
        height: parent.height
        // Pixel Art: apretado, el botón baja sobre su sombra.
        x: Theme.pixel && root.pressed ? 4 : 0
        y: Theme.pixel && root.pressed ? 4 : 0
        scale: !Theme.pixel && root.pressed ? 0.95 : 1

        Behavior on scale {
            NumberAnimation {
                duration: Theme.animMs / 2
                easing.type: Easing.OutBack
            }
        }

        Rectangle {
            anchors.fill: parent
            radius: Theme.radius(root.pressed ? 12 : height / 2)
            color: root.filled ? Theme.c.accent : (Theme.pixel ? Theme.c.surfaceHighest : "transparent")
            border.width: Theme.pixel ? Theme.border : (root.filled ? 0 : 1)
            border.color: Theme.c.outline

            Behavior on radius {
                NumberAnimation {
                    duration: Theme.animMs / 2
                }
            }

            // Capa de estado de Material: el color del texto, muy transparente.
            Rectangle {
                anchors.fill: parent
                radius: parent.radius
                color: root.ink
                opacity: !root.enabled ? 0 : (root.pressed ? 0.16 : (area.containsMouse ? 0.08 : 0))

                Behavior on opacity {
                    NumberAnimation {
                        duration: Theme.animMs / 2
                    }
                }
            }
        }

        Row {
            id: content
            anchors.centerIn: parent
            spacing: 6

            Icon {
                visible: root.icon !== ""
                anchors.verticalCenter: parent.verticalCenter
                name: root.icon
                size: 18
                color: root.ink
            }

            Text {
                anchors.verticalCenter: parent.verticalCenter
                text: root.text
                color: root.ink
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 21 : 14
                font.weight: Font.DemiBold
            }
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
