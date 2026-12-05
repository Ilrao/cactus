import QtQuick
import Quickshell
import Quickshell.Wayland
import qs.theme

// Panel de control: pantalla, sonido, red, Bluetooth, energía, coolers y RGB.
// Esc o clic afuera lo cierra.
PanelWindow {
    id: win

    visible: PanelState.open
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
    WlrLayershell.namespace: "cactus-panel"

    // La página abierta (la usa la vista previa).
    readonly property var currentPage: page.item

    Rectangle {
        anchors.fill: parent
        color: Theme.c.shadow
        opacity: 0.45
    }

    MouseArea {
        anchors.fill: parent
        onClicked: PanelState.open = false
    }

    Item {
        id: frame

        focus: true
        Keys.onEscapePressed: PanelState.open = false

        anchors.centerIn: parent
        width: Math.min(parent.width - 80, 1320)
        height: Math.min(parent.height - 60, 820)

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
            radius: Theme.radius(40)
            color: Theme.c.surface
            border.width: Theme.border
            border.color: Theme.c.outline
        }

        // Pixel Art: barra de título de ventana.
        Rectangle {
            id: titleBar
            visible: Theme.pixel
            x: Theme.border
            y: Theme.border
            width: parent.width - Theme.border * 2
            height: Theme.pixel ? 40 : 0
            color: Theme.c.accent

            Text {
                anchors.verticalCenter: parent.verticalCenter
                x: 14
                text: "PANEL DE CONTROL"
                color: Theme.c.onAccent
                font.family: Theme.fontDisplay
                font.pixelSize: 12
            }

            Text {
                anchors.verticalCenter: parent.verticalCenter
                anchors.right: parent.right
                anchors.rightMargin: 14
                text: "X"
                color: Theme.c.onAccent
                font.family: Theme.fontDisplay
                font.pixelSize: 12

                MouseArea {
                    anchors.fill: parent
                    anchors.margins: -8
                    cursorShape: Qt.PointingHandCursor
                    onClicked: PanelState.open = false
                }
            }
        }

        // Secciones.
        Item {
            id: nav

            anchors.top: Theme.pixel ? titleBar.bottom : parent.top
            anchors.bottom: parent.bottom
            anchors.bottomMargin: Theme.border
            x: Theme.border
            width: Theme.pixel ? 220 : 120

            Rectangle {
                anchors.fill: parent
                visible: Theme.pixel
                color: Theme.c.bg
            }

            Column {
                y: Theme.pixel ? 20 : 32
                width: parent.width
                spacing: Theme.pixel ? 4 : 12

                Repeater {
                    model: PanelState.sections

                    Item {
                        id: entry

                        required property var modelData
                        readonly property bool active: PanelState.section === modelData.id

                        width: nav.width
                        height: Theme.pixel ? 38 : 58

                        // Material: indicador en píldora con la letra y la etiqueta abajo.
                        Column {
                            visible: !Theme.pixel
                            anchors.centerIn: parent
                            spacing: 4

                            Rectangle {
                                anchors.horizontalCenter: parent.horizontalCenter
                                width: 56
                                height: 32
                                radius: 16
                                color: entry.active ? Theme.c.accentContainer : "transparent"

                                Text {
                                    anchors.centerIn: parent
                                    text: entry.modelData.glyph
                                    color: entry.active ? Theme.c.onAccentContainer : Theme.c.textDim
                                    font.family: Theme.fontDisplay
                                    font.pixelSize: 16
                                    font.weight: Font.Bold
                                }
                            }

                            Text {
                                anchors.horizontalCenter: parent.horizontalCenter
                                text: entry.modelData.label
                                color: entry.active ? Theme.c.text : Theme.c.textDim
                                font.family: Theme.fontBody
                                font.pixelSize: 12
                                font.weight: entry.active ? Font.DemiBold : Font.Normal
                            }
                        }

                        // Pixel Art: renglón con flecha en el elegido.
                        Rectangle {
                            visible: Theme.pixel
                            anchors.fill: parent
                            color: entry.active ? Theme.c.accent : "transparent"

                            Text {
                                anchors.verticalCenter: parent.verticalCenter
                                x: 14
                                text: (entry.active ? "> " : "  ") + entry.modelData.label
                                color: entry.active ? Theme.c.onAccent : Theme.c.text
                                font.family: Theme.fontBody
                                font.pixelSize: 26
                            }
                        }

                        MouseArea {
                            anchors.fill: parent
                            cursorShape: Qt.PointingHandCursor
                            onClicked: PanelState.section = entry.modelData.id
                        }
                    }
                }
            }
        }

        Loader {
            id: page

            anchors.top: Theme.pixel ? titleBar.bottom : parent.top
            anchors.topMargin: Theme.pixel ? 28 : 36
            anchors.bottom: parent.bottom
            anchors.bottomMargin: Theme.pixel ? 28 : 36
            anchors.left: nav.right
            anchors.leftMargin: Theme.pixel ? 32 : 40
            anchors.right: parent.right
            anchors.rightMargin: Theme.pixel ? 32 : 40

            // Las páginas se crean al abrirlas: así no consultan nada con el panel cerrado.
            active: PanelState.open
            source: {
                switch (PanelState.section) {
                case "sound":
                    return "SoundPage.qml";
                case "network":
                    return "NetworkPage.qml";
                case "bluetooth":
                    return "BluetoothPage.qml";
                case "power":
                    return "PowerPage.qml";
                case "fans":
                    return "FansPage.qml";
                case "rgb":
                    return "RgbPage.qml";
                case "themes":
                    return "ThemesPage.qml";
                default:
                    return "DisplayPage.qml";
                }
            }
        }
    }
}
