import QtQuick
import qs.theme
import qs.common

// Un deslizador de los paneles del notch: nombre y valor arriba; abajo, −,
// la barra (clic o arrastrar) y +.
Column {
    id: root

    property string label
    property real value: 0 // de 0 a 1
    property bool muted: false
    signal moved(real value)

    width: parent ? parent.width : 300
    spacing: 6

    Item {
        width: parent.width
        height: 18

        // Un nombre largo (la salida de audio) se corta con "…" antes del
        // valor, sin pisarlo.
        Text {
            x: 4
            width: parent.width - 4 - value.implicitWidth - 12
            text: root.label
            elide: Text.ElideRight
            color: Theme.notchFg
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 18 : 13
        }

        Text {
            id: value
            anchors.right: parent.right
            text: root.muted ? I18n.tr("Silencio") : Math.round(root.value * 100) + "%"
            color: Theme.notchFgDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 18 : 12
        }
    }

    Row {
        width: parent.width
        spacing: 8

        component Step: Rectangle {
            property string icon
            signal tapped
            width: 30
            height: 30
            radius: Theme.radius(15)
            color: stepArea.containsMouse ? Theme.notchTrack : Theme.notchRaised

            Icon {
                anchors.centerIn: parent
                name: parent.icon
                size: 16
                color: Theme.notchFg
            }

            MouseArea {
                id: stepArea
                anchors.fill: parent
                hoverEnabled: true
                cursorShape: Qt.PointingHandCursor
                onClicked: parent.tapped()
            }
        }

        Step {
            icon: "remove"
            onTapped: root.moved(Math.max(0, root.value - 0.05))
        }

        Item {
            width: parent.width - 76
            height: 30

            Rectangle {
                id: track
                anchors.verticalCenter: parent.verticalCenter
                width: parent.width
                height: 8
                radius: Theme.radius(4)
                color: Theme.notchTrack

                Rectangle {
                    width: parent.width * Math.max(0, Math.min(1, root.value))
                    height: parent.height
                    radius: parent.radius
                    color: root.muted ? Theme.notchFgDim : Theme.notchAccent
                }
            }

            MouseArea {
                anchors.fill: parent
                cursorShape: Qt.PointingHandCursor
                onPressed: mouse => root.moved(Math.max(0, Math.min(1, mouse.x / width)))
                onPositionChanged: mouse => {
                    if (pressed)
                        root.moved(Math.max(0, Math.min(1, mouse.x / width)));
                }
            }
        }

        Step {
            icon: "add"
            onTapped: root.moved(Math.min(1, root.value + 0.05))
        }
    }
}
