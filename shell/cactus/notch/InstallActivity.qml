import QtQuick
import qs.theme
import qs.common
import qs.launcher

// Una instalación del launcher en el notch, mientras el launcher está
// cerrado: el paquete, qué está haciendo y el avance (en Pixel Art, en
// bloques). Al terminar dice que quedó instalado.
Item {
    id: root

    readonly property bool done: Packages.phase === "done"
    readonly property real percent: root.done ? 100 : Packages.percent

    implicitWidth: Theme.pixel ? 460 : 420
    implicitHeight: column.implicitHeight + 6

    Column {
        id: column
        width: parent.width
        spacing: 12

        Row {
            width: parent.width
            spacing: 14

            Rectangle {
                id: badge
                width: 46
                height: 46
                radius: Theme.radius(23)
                color: root.done ? Theme.c.accent : Theme.notchRaised
                border.width: Theme.pixel ? 3 : 0
                border.color: Theme.c.shadow

                Icon {
                    anchors.centerIn: parent
                    name: root.done ? "check" : "package_2"
                    size: 24
                    filled: true
                    color: root.done ? Theme.c.onAccent : Theme.c.accent
                }
            }

            Column {
                width: parent.width - badge.width - pct.width - 28
                anchors.verticalCenter: parent.verticalCenter
                spacing: 2

                Text {
                    width: parent.width
                    text: (root.done ? "Se instaló " : "Instalando ") + Packages.job
                    color: Theme.notchFg
                    font.family: Theme.pixel ? Theme.fontDisplay : Theme.fontBody
                    font.pixelSize: Theme.pixel ? 11 : 16
                    font.weight: Font.DemiBold
                    elide: Text.ElideRight
                }

                Text {
                    width: parent.width
                    text: root.done ? "Ya está en el launcher" : (Packages.label || "Preparando")
                    color: Theme.notchFgDim
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 19 : 13
                    elide: Text.ElideRight
                }
            }

            Text {
                id: pct
                anchors.verticalCenter: parent.verticalCenter
                text: Math.round(root.percent) + " %"
                color: Theme.c.accent
                font.family: Theme.pixel ? Theme.fontDisplay : Theme.fontBody
                font.pixelSize: Theme.pixel ? 16 : 26
                font.weight: Font.Bold
            }
        }

        // Material: una barra; Pixel Art: bloques.
        Rectangle {
            visible: !Theme.pixel
            width: parent.width
            height: 8
            radius: 4
            color: Theme.notchTrack

            Rectangle {
                width: parent.width * root.percent / 100
                height: parent.height
                radius: 4
                color: Theme.c.accent

                Behavior on width {
                    NumberAnimation {
                        duration: Theme.animMs
                    }
                }
            }
        }

        Row {
            visible: Theme.pixel
            width: parent.width
            spacing: 3

            Repeater {
                model: 20

                delegate: Rectangle {
                    required property int index
                    width: (parent.width - 3 * 19) / 20
                    height: 14
                    color: (index + 1) * 5 <= root.percent ? Theme.c.accent : Theme.notchTrack
                }
            }
        }
    }
}
