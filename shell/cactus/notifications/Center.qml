import QtQuick
import Quickshell
import Quickshell.Wayland
import qs.theme
import qs.common

// Centro de notificaciones: las anteriores, "No molestar" y "Limpiar todo".
// Se abre desde la campanita de la barra; Esc o clic afuera lo cierra.
PanelWindow {
    id: win

    visible: reveal.active
    anchors {
        top: true
        bottom: true
        left: true
        right: true
    }
    exclusionMode: ExclusionMode.Ignore
    focusable: true
    color: "transparent"
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.keyboardFocus: WlrKeyboardFocus.OnDemand
    WlrLayershell.namespace: "cactus-notifications"

    // Entra deslizándose desde la derecha.
    Reveal {
        id: reveal
        open: Notifs.centerOpen
        distance: 60
    }

    MouseArea {
        anchors.fill: parent
        onClicked: Notifs.centerOpen = false
    }

    Item {
        id: panel

        focus: true
        Keys.onEscapePressed: Notifs.centerOpen = false

        width: 420
        anchors.top: parent.top
        anchors.bottom: parent.bottom
        anchors.right: parent.right
        anchors.topMargin: 72
        anchors.bottomMargin: 16
        anchors.rightMargin: 16 - reveal.shift
        opacity: reveal.opacity

        MouseArea {
            anchors.fill: parent
        }

        Rectangle {
            visible: Theme.pixel
            x: Theme.shadowOffset
            y: Theme.shadowOffset
            width: parent.width
            height: parent.height
            color: Theme.c.shadow
        }

        Rectangle {
            anchors.fill: parent
            radius: Theme.radius(36)
            color: Theme.c.surface
            border.width: Theme.border
            border.color: Theme.c.outline
        }

        Column {
            id: header

            x: 20
            y: 20
            width: parent.width - 40
            spacing: 14

            Text {
                text: "Notificaciones"
                color: Theme.c.text
                font.family: Theme.fontDisplay
                font.pixelSize: Theme.pixel ? 14 : 24
                font.weight: Font.DemiBold
            }

            Row {
                width: parent.width
                spacing: 12

                // Interruptor de "No molestar".
                Rectangle {
                    id: dndSwitch
                    width: 52
                    height: 32
                    radius: Theme.radius(16)
                    color: Notifs.dnd ? Theme.c.accent : Theme.c.surfaceHighest
                    border.width: Theme.pixel ? 0 : (Notifs.dnd ? 0 : 2)
                    border.color: Theme.c.outline

                    Rectangle {
                        anchors.verticalCenter: parent.verticalCenter
                        x: Notifs.dnd ? parent.width - width - 6 : 6
                        width: Notifs.dnd ? 22 : 16
                        height: width
                        radius: Theme.radius(width / 2)
                        color: Notifs.dnd ? Theme.c.onAccent : Theme.c.textDim

                        Behavior on x {
                            NumberAnimation {
                                duration: Theme.animMs
                                easing.type: Easing.OutBack
                            }
                        }
                    }

                    MouseArea {
                        anchors.fill: parent
                        cursorShape: Qt.PointingHandCursor
                        onClicked: Notifs.dnd = !Notifs.dnd
                    }
                }

                Text {
                    anchors.verticalCenter: dndSwitch.verticalCenter
                    width: parent.width - dndSwitch.width - clearButton.width - 24
                    text: "No molestar"
                    color: Theme.c.text
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 20 : 15
                }

                Rectangle {
                    id: clearButton
                    visible: Notifs.all.length > 0
                    anchors.verticalCenter: dndSwitch.verticalCenter
                    width: clearLabel.implicitWidth + 28
                    height: 36
                    radius: Theme.radius(18)
                    color: Theme.pixel ? Theme.c.surfaceHigh : "transparent"
                    border.width: Theme.pixel ? 0 : 1
                    border.color: Theme.c.outline

                    Text {
                        id: clearLabel
                        anchors.centerIn: parent
                        text: "Limpiar todo"
                        color: Theme.c.accent
                        font.family: Theme.fontBody
                        font.pixelSize: Theme.pixel ? 19 : 14
                        font.weight: Font.DemiBold
                    }

                    MouseArea {
                        anchors.fill: parent
                        cursorShape: Qt.PointingHandCursor
                        onClicked: Notifs.clear()
                    }
                }
            }
        }

        ListView {
            anchors.top: header.bottom
            anchors.topMargin: 20
            anchors.bottom: parent.bottom
            anchors.bottomMargin: 20
            anchors.horizontalCenter: parent.horizontalCenter
            width: 380 + Theme.shadowOffset
            clip: true
            spacing: 12
            model: Notifs.all

            delegate: NotificationCard {
                required property var modelData
                notification: modelData
            }
        }

        Text {
            visible: Notifs.all.length === 0
            anchors.centerIn: parent
            text: "No hay notificaciones."
            color: Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 20 : 15
        }
    }
}
