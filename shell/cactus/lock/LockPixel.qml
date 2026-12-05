import QtQuick
import qs.theme
import qs.notifications

// Bloqueo en Pixel Art: reloj arriba, ventana "Sesión bloqueada" al medio
// y los botones de energía abajo.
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

    // Horizonte en franjas.
    Rectangle {
        y: root.height * 0.78
        width: root.width
        height: root.height * 0.22
        color: Theme.c.decor
    }

    Rectangle {
        y: root.height * 0.87
        width: root.width
        height: root.height * 0.13
        color: Theme.c.decor2
    }

    Column {
        id: top
        anchors.horizontalCenter: parent.horizontalCenter
        y: root.height * 0.09
        spacing: 18

        Item {
            anchors.horizontalCenter: parent.horizontalCenter
            width: clockText.implicitWidth + Theme.shadowOffset
            height: clockText.implicitHeight + Theme.shadowOffset

            Text {
                x: Theme.shadowOffset
                y: Theme.shadowOffset
                text: clockText.text
                color: Theme.c.shadow
                font: clockText.font
            }

            Text {
                id: clockText
                text: root.hours + ":" + root.minutes
                color: Theme.c.accent
                font.family: Theme.fontDisplay
                font.pixelSize: 72
            }
        }

        Text {
            anchors.horizontalCenter: parent.horizontalCenter
            text: root.day
            color: Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: 32
        }
    }

    Item {
        id: win

        anchors.horizontalCenter: parent.horizontalCenter
        y: top.y + top.height + 44
        width: 460
        height: body.implicitHeight + 36 + 48

        Rectangle {
            x: Theme.shadowOffset
            y: Theme.shadowOffset
            width: parent.width
            height: parent.height
            color: Theme.c.shadow
        }

        Rectangle {
            anchors.fill: parent
            color: Theme.c.surface
            border.width: Theme.border
            border.color: Theme.c.outline
        }

        Rectangle {
            id: titleBar
            x: Theme.border
            y: Theme.border
            width: parent.width - Theme.border * 2
            height: 36
            color: Theme.c.accent

            Text {
                anchors.verticalCenter: parent.verticalCenter
                x: 14
                // Press Start 2P no tiene mayúsculas acentuadas.
                text: root.greeter ? "INICIAR SESION" : "PANTALLA BLOQUEADA"
                color: Theme.c.onAccent
                font.family: Theme.fontDisplay
                font.pixelSize: 12
            }

            Row {
                anchors.verticalCenter: parent.verticalCenter
                anchors.right: parent.right
                anchors.rightMargin: 12
                spacing: 6

                Repeater {
                    model: 3

                    Rectangle {
                        width: 10
                        height: 10
                        color: Theme.c.onAccent
                    }
                }
            }
        }

        Column {
            id: body

            anchors.top: titleBar.bottom
            anchors.topMargin: 24
            anchors.horizontalCenter: parent.horizontalCenter
            width: parent.width - 56
            spacing: 16

            Row {
                spacing: 18

                // Avatar: ~/.face o la inicial en un bloque.
                Rectangle {
                    width: 76
                    height: 76
                    color: Theme.c.accentContainer
                    border.width: Theme.border
                    border.color: Theme.c.outline

                    Text {
                        visible: face.status !== Image.Ready
                        anchors.centerIn: parent
                        text: root.auth.user.charAt(0).toUpperCase()
                        color: Theme.c.accent
                        font.family: Theme.fontDisplay
                        font.pixelSize: 28
                    }

                    Image {
                        id: face
                        anchors.fill: parent
                        anchors.margins: Theme.border
                        source: root.auth.face
                        fillMode: Image.PreserveAspectCrop
                        smooth: false
                        visible: status === Image.Ready
                    }
                }

                Column {
                    anchors.verticalCenter: parent.verticalCenter
                    spacing: 4

                    Text {
                        text: root.auth.user
                        color: Theme.c.text
                        font.family: Theme.fontBody
                        font.pixelSize: 34
                    }

                    Text {
                        text: root.auth.busy ? "Verificando..." : "Escribí tu contraseña"
                        color: Theme.c.textDim
                        font.family: Theme.fontBody
                        font.pixelSize: 22
                    }
                }
            }

            // Campo de contraseña con cursor de bloque.
            Rectangle {
                width: parent.width
                height: 52
                color: Theme.c.bg
                border.width: Theme.border
                border.color: root.auth.messageIsError && root.auth.message !== "" ? Theme.c.accent2 : Theme.c.outline

                Row {
                    anchors.verticalCenter: parent.verticalCenter
                    x: 16
                    spacing: 2

                    Text {
                        anchors.verticalCenter: parent.verticalCenter
                        text: "*".repeat(Math.min(root.auth.input.length, 30))
                        color: Theme.c.text
                        font.family: Theme.fontBody
                        font.pixelSize: 30
                    }

                    Rectangle {
                        id: cursor
                        anchors.verticalCenter: parent.verticalCenter
                        width: 14
                        height: 26
                        color: Theme.c.accent
                    }
                }

                Timer {
                    interval: 530
                    repeat: true
                    running: true
                    onTriggered: cursor.visible = !cursor.visible
                }

                MouseArea {
                    anchors.fill: parent
                    onClicked: root.focusField()
                }
            }

            Item {
                width: parent.width
                height: 48

                Text {
                    anchors.verticalCenter: parent.verticalCenter
                    width: parent.width - enter.width - 16
                    text: root.auth.message
                    color: root.auth.messageIsError ? Theme.c.accent2 : Theme.c.textDim
                    font.family: Theme.fontBody
                    font.pixelSize: 22
                    elide: Text.ElideRight
                }

                Item {
                    id: enter
                    anchors.right: parent.right
                    width: enterLabel.implicitWidth + 40
                    height: 44

                    Rectangle {
                        x: 4
                        y: 4
                        width: parent.width
                        height: parent.height
                        color: Theme.c.shadow
                    }

                    Rectangle {
                        anchors.fill: parent
                        color: Theme.c.accent
                        border.width: Theme.border
                        border.color: Theme.c.outline
                    }

                    Text {
                        id: enterLabel
                        anchors.centerIn: parent
                        text: "ENTRAR"
                        color: Theme.c.onAccent
                        font.family: Theme.fontDisplay
                        font.pixelSize: 12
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
            }
        }
    }

    // Resumen sin contenido: cuántas notificaciones hay y la batería.
    Column {
        anchors.horizontalCenter: parent.horizontalCenter
        y: win.y + win.height + 30
        spacing: 6

        // Pantalla de inicio: elegir con qué usuario entrar.
        UserSwitcher {
            visible: root.greeter && root.auth.canSwitch
            anchors.horizontalCenter: parent.horizontalCenter
            auth: root.auth
        }

        Text {
            visible: !root.greeter || root.auth.batteryText !== ""
            anchors.horizontalCenter: parent.horizontalCenter
            text: {
                if (root.greeter)
                    return root.auth.batteryText;
                const n = Notifs.all.length;
                const parts = [n === 1 ? "1 notificación" : n + " notificaciones"];
                if (root.auth.batteryText !== "")
                    parts.push(root.auth.batteryText);
                return parts.join("  ·  ");
            }
            color: Theme.c.text
            font.family: Theme.fontBody
            font.pixelSize: 26
        }

        Text {
            visible: !root.greeter
            anchors.horizontalCenter: parent.horizontalCenter
            text: "Tuna solo responde preguntas y maneja la música."
            color: Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: 22
        }
    }

    PowerRow {
        auth: root.auth
        anchors.horizontalCenter: parent.horizontalCenter
        anchors.bottom: parent.bottom
        anchors.bottomMargin: 36
    }
}
