import QtQuick
import Quickshell
import Quickshell.Wayland
import qs.theme
import qs.common

// El cartelito del OSD, abajo en el medio (arriba del dock): un ícono, una
// barra (volumen y brillo) y el valor o el texto. No recibe clics.
PanelWindow {
    id: win

    visible: reveal.active
    anchors {
        bottom: true
    }
    margins {
        bottom: 84
    }
    implicitWidth: pill.width + Theme.shadowOffset
    implicitHeight: pill.height + Theme.shadowOffset
    exclusionMode: ExclusionMode.Ignore
    color: "transparent"
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.keyboardFocus: WlrKeyboardFocus.None
    WlrLayershell.namespace: "cactus-osd"
    mask: Region {}

    Reveal {
        id: reveal
        item: win.contentItem
        open: OsdState.shown
        distance: 12
    }

    Item {
        id: pill

        width: Math.max(300, row.implicitWidth + 40)
        height: 56
        opacity: reveal.opacity
        scale: reveal.scale
        transform: Translate {
            y: reveal.shift
        }

        Rectangle {
            visible: Theme.hard
            x: Theme.shadowOffset
            y: Theme.shadowOffset
            width: parent.width
            height: parent.height
            color: Theme.c.shadow
        }

        Rectangle {
            anchors.fill: parent
            radius: Theme.radius(28)
            color: Theme.c.surfaceHigh
            border.width: Theme.border
            border.color: Theme.c.outline
        }

        Row {
            id: row
            anchors.verticalCenter: parent.verticalCenter
            x: 20
            spacing: 14

            Icon {
                anchors.verticalCenter: parent.verticalCenter
                name: OsdState.icon
                size: 22
                filled: OsdState.kind === "caps" && OsdState.text.endsWith("activado") && !OsdState.text.endsWith("desactivado")
                color: Theme.c.text
            }

            Rectangle {
                visible: OsdState.hasBar
                anchors.verticalCenter: parent.verticalCenter
                width: 180
                height: Theme.hard ? 10 : 8
                radius: Theme.radius(4)
                color: Theme.c.surfaceHighest

                Rectangle {
                    width: parent.width * Math.max(0, Math.min(1, OsdState.value / 100))
                    height: parent.height
                    radius: parent.radius
                    color: OsdState.kind === "brightness" ? Theme.c.accent2 : Theme.c.accent

                    Behavior on width {
                        NumberAnimation {
                            duration: Theme.animMs / 2
                        }
                    }
                }
            }

            Text {
                anchors.verticalCenter: parent.verticalCenter
                text: OsdState.text
                color: Theme.c.text
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 20 : 14
                font.weight: Font.Medium
            }
        }
    }
}
