import QtQuick
import qs.theme
import qs.notifications

// Bloqueo en Material 3 Expressive: reloj grande apilado a la izquierda y
// la tarjeta del usuario a la derecha.
Item {
    id: root

    // De dónde sale lo que se muestra y qué hace Entrar: el bloqueo
    // (LockState) o la pantalla de inicio (GreeterState, con greeter: true).
    property var auth: LockState
    property bool greeter: false

    required property string hours
    required property string minutes
    required property string day
    signal focusField

    // Formas de fondo.
    Rectangle {
        x: -root.width * 0.12
        y: root.height * 0.42
        width: root.height * 0.75
        height: width
        radius: width / 2
        color: Theme.c.decor
    }

    Rectangle {
        x: root.width * 0.72
        y: -root.height * 0.16
        width: root.height * 0.62
        height: root.height * 0.55
        radius: height / 2
        color: Theme.c.decor2
    }

    Column {
        anchors.verticalCenter: parent.verticalCenter
        anchors.verticalCenterOffset: -20
        x: root.width * 0.1
        // Las cifras van pegadas, como en el diseño.
        spacing: -clockSize * 0.3

        readonly property real clockSize: Math.min(220, root.height * 0.26)

        Text {
            text: root.hours
            color: Theme.c.accent
            font.family: Theme.fontDisplay
            font.pixelSize: parent.clockSize
            font.weight: Font.Black
        }

        Text {
            text: root.minutes
            color: Theme.c.onAccentContainer
            font.family: Theme.fontDisplay
            font.pixelSize: parent.clockSize
            font.weight: Font.Light
        }

        Text {
            topPadding: parent.clockSize * 0.3 + 24
            text: root.day
            color: Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: 26
        }
    }

    Column {
        anchors.verticalCenter: parent.verticalCenter
        anchors.verticalCenterOffset: -20
        anchors.right: parent.right
        anchors.rightMargin: root.width * 0.1
        width: 440
        spacing: 14

        Rectangle {
            width: parent.width
            height: card.implicitHeight + 64
            radius: 48
            color: Theme.c.surface

            Column {
                id: card

                anchors.centerIn: parent
                width: parent.width - 64
                spacing: 18

                // Avatar: ~/.face o la inicial, sobre una forma de "galleta".
                Item {
                    anchors.horizontalCenter: parent.horizontalCenter
                    width: 104
                    height: 104

                    Repeater {
                        model: [0, 30, 60]

                        Rectangle {
                            required property int modelData
                            anchors.fill: parent
                            anchors.margins: 6
                            radius: 30
                            rotation: modelData
                            color: Theme.c.accentContainer
                        }
                    }

                    Text {
                        visible: face.status !== Image.Ready
                        anchors.centerIn: parent
                        text: root.auth.user.charAt(0).toUpperCase()
                        color: Theme.c.onAccentContainer
                        font.family: Theme.fontDisplay
                        font.pixelSize: 44
                        font.weight: Font.Bold
                    }

                    Image {
                        id: face
                        anchors.fill: parent
                        anchors.margins: 10
                        source: root.auth.face
                        fillMode: Image.PreserveAspectCrop
                        visible: status === Image.Ready
                    }
                }

                Text {
                    anchors.horizontalCenter: parent.horizontalCenter
                    text: root.auth.user
                    color: Theme.c.text
                    font.family: Theme.fontDisplay
                    font.pixelSize: 28
                    font.weight: Font.DemiBold
                }

                // Campo de contraseña: puntos y botón para entrar.
                Rectangle {
                    width: parent.width
                    height: 64
                    radius: 32
                    color: Theme.c.surfaceHighest
                    border.width: root.auth.messageIsError && root.auth.message !== "" ? 2 : 0
                    border.color: Theme.c.accent2

                    Text {
                        visible: root.auth.input === ""
                        anchors.verticalCenter: parent.verticalCenter
                        x: 26
                        text: root.auth.busy ? "Verificando…" : "Contraseña"
                        color: Theme.c.textDim
                        font.family: Theme.fontBody
                        font.pixelSize: 17
                    }

                    Row {
                        anchors.verticalCenter: parent.verticalCenter
                        x: 26
                        width: parent.width - 100
                        clip: true
                        spacing: 8

                        Repeater {
                            model: root.auth.input.length

                            Rectangle {
                                width: 12
                                height: 12
                                radius: 6
                                color: Theme.c.text
                            }
                        }
                    }

                    Rectangle {
                        anchors.verticalCenter: parent.verticalCenter
                        anchors.right: parent.right
                        anchors.rightMargin: 8
                        width: 48
                        height: 48
                        radius: 24
                        color: root.auth.input === "" ? Theme.c.surfaceHigh : Theme.c.accent

                        Text {
                            anchors.centerIn: parent
                            text: "→"
                            color: root.auth.input === "" ? Theme.c.textDim : Theme.c.onAccent
                            font.family: Theme.fontBody
                            font.pixelSize: 24
                            font.weight: Font.Bold
                        }

                        MouseArea {
                            anchors.fill: parent
                            cursorShape: Qt.PointingHandCursor
                            onClicked: {
                                root.focusField();
                                root.auth.submit();
                            }
                        }
                    }

                    MouseArea {
                        anchors.fill: parent
                        anchors.rightMargin: 64
                        onClicked: root.focusField()
                    }
                }

                Text {
                    visible: text !== ""
                    width: parent.width
                    horizontalAlignment: Text.AlignHCenter
                    text: root.auth.message
                    color: root.auth.messageIsError ? Theme.c.accent2 : Theme.c.textDim
                    font.family: Theme.fontBody
                    font.pixelSize: 15
                    elide: Text.ElideRight
                }
            }
        }

        // Pantalla de inicio: elegir con qué usuario entrar.
        UserSwitcher {
            visible: root.greeter && root.auth.canSwitch
            anchors.horizontalCenter: parent.horizontalCenter
            auth: root.auth
        }

        // Resumen sin contenido: solo cuántas notificaciones hay.
        Rectangle {
            visible: !root.greeter
            width: parent.width
            height: 72
            radius: 36
            color: Theme.c.surface

            Rectangle {
                id: count
                anchors.verticalCenter: parent.verticalCenter
                x: 12
                width: 48
                height: 48
                radius: 24
                color: Notifs.all.length > 0 ? Theme.c.accent : Theme.c.surfaceHigh

                Text {
                    anchors.centerIn: parent
                    text: Notifs.all.length
                    color: Notifs.all.length > 0 ? Theme.c.onAccent : Theme.c.textDim
                    font.family: Theme.fontDisplay
                    font.pixelSize: 19
                    font.weight: Font.Bold
                }
            }

            Column {
                anchors.verticalCenter: parent.verticalCenter
                anchors.left: count.right
                anchors.leftMargin: 16
                anchors.right: parent.right
                anchors.rightMargin: 20
                spacing: 2

                Text {
                    text: Notifs.all.length === 1 ? "notificación nueva" : "notificaciones nuevas"
                    color: Theme.c.text
                    font.family: Theme.fontBody
                    font.pixelSize: 16
                    font.weight: Font.Medium
                }

                Text {
                    width: parent.width
                    text: "Tuna solo responde preguntas y maneja la música."
                    color: Theme.c.textDim
                    font.family: Theme.fontBody
                    font.pixelSize: 13
                    elide: Text.ElideRight
                }
            }
        }
    }

    Text {
        anchors.left: parent.left
        anchors.leftMargin: root.width * 0.1
        anchors.bottom: parent.bottom
        anchors.bottomMargin: 44
        text: root.auth.batteryText
        color: Theme.c.textDim
        font.family: Theme.fontBody
        font.pixelSize: 16
    }

    PowerRow {
        auth: root.auth
        anchors.right: parent.right
        anchors.rightMargin: root.width * 0.1
        anchors.bottom: parent.bottom
        anchors.bottomMargin: 32
    }
}
