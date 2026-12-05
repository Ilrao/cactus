import QtQuick
import Quickshell
import Quickshell.Wayland
import qs.theme
import qs.common

// La ventana que pide la contraseña cuando algo necesita permisos de root.
// Una tarjeta en el medio de la pantalla: qué se pide, para qué usuario y
// la contraseña. Enter autoriza, Esc cancela; un clic afuera no la cierra
// (pedir permisos no se tiene que poder descartar sin querer). Si la
// contraseña está mal, el campo se pone rojo, tiembla y lo dice. Diseño de
// foo-shell (Ilrao/foo-shell, MIT).
PanelWindow {
    id: win

    readonly property var flow: PolkitState.flow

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
    WlrLayershell.keyboardFocus: PolkitState.pending ? WlrKeyboardFocus.Exclusive : WlrKeyboardFocus.None
    WlrLayershell.namespace: "cactus-polkit"

    Reveal {
        id: reveal
        open: PolkitState.pending
        distance: -24
    }

    readonly property bool asking: !!win.flow && win.flow.isResponseRequired
    readonly property bool wrong: !!win.flow && win.flow.failed

    function submit() {
        if (!win.asking)
            return;
        const answer = input.text;
        // Se borra antes de seguir: la contraseña no queda en el campo.
        input.text = "";
        win.flow.submit(answer);
    }

    function cancel() {
        input.text = "";
        if (win.flow)
            win.flow.cancelAuthenticationRequest();
    }

    // Cada vez que polkit pide la contraseña (la primera o un nuevo intento),
    // el campo arranca vacío y con el foco.
    Connections {
        target: win.flow

        function onIsResponseRequiredChanged() {
            input.text = "";
            if (win.asking)
                input.forceActiveFocus();
        }

        function onFailedChanged() {
            if (win.wrong)
                shake.restart();
        }
    }
    onVisibleChanged: if (visible) {
        input.text = "";
        input.forceActiveFocus();
    }

    // Fondo oscurecido; un clic afuera no cancela.
    Rectangle {
        anchors.fill: parent
        color: Theme.c.shadow
        opacity: (Theme.pixel ? 0.7 : 0.55) * Theme.frames(Math.min(1, reveal.value))

        MouseArea {
            anchors.fill: parent
        }
    }

    Item {
        id: card

        anchors.centerIn: parent
        anchors.verticalCenterOffset: reveal.shift
        width: Math.min(460, parent.width - 40)
        height: column.implicitHeight + 40
        opacity: reveal.opacity
        scale: reveal.scale

        // Pixel Art: sombra dura.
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
            radius: Theme.radius(28)
            color: Theme.c.surface
            border.width: Theme.pixel ? Theme.border : 1
            border.color: Theme.pixel ? Theme.c.outline : Theme.c.surfaceHighest
        }

        Column {
            id: column

            x: 20
            y: 20
            width: parent.width - 40
            spacing: 14

            // Candado, título y qué se pide.
            Row {
                width: parent.width
                spacing: 14

                Rectangle {
                    width: 44
                    height: 44
                    radius: Theme.radius(22)
                    color: Theme.c.accentContainer
                    border.width: Theme.pixel ? 2 : 0
                    border.color: Theme.c.outline

                    Icon {
                        anchors.centerIn: parent
                        name: "lock"
                        size: 22
                        filled: true
                        color: Theme.c.onAccentContainer
                    }
                }

                Column {
                    width: parent.width - 58
                    anchors.verticalCenter: parent.verticalCenter
                    spacing: 2

                    Text {
                        width: parent.width
                        text: "Se necesita autorización"
                        color: Theme.c.text
                        font.family: Theme.pixel ? Theme.fontDisplay : Theme.fontBody
                        font.pixelSize: Theme.pixel ? 13 : 17
                        font.weight: Font.DemiBold
                        wrapMode: Text.Wrap
                    }

                    // Lo escribe la app que pidió el permiso, y para qué usuario.
                    Text {
                        width: parent.width
                        text: {
                            const f = win.flow;
                            if (!f)
                                return "";
                            const who = f.selectedIdentity ? f.selectedIdentity.displayName || f.selectedIdentity.string : "";
                            return f.message + (who ? " · usuario «" + who.replace(/^unix-user:/, "") + "»" : "");
                        }
                        color: Theme.c.textDim
                        font.family: Theme.fontBody
                        font.pixelSize: Theme.pixel ? 18 : 13
                        wrapMode: Text.Wrap
                    }
                }
            }

            // La contraseña.
            Rectangle {
                id: field

                width: parent.width
                height: Theme.pixel ? 46 : 52
                radius: Theme.radius(16)
                color: Theme.pixel ? Theme.c.bg : Theme.c.surfaceHigh
                border.width: Theme.pixel ? Theme.border : 2
                border.color: win.wrong ? Theme.c.accent2 : (input.activeFocus ? Theme.c.accent : (Theme.pixel ? Theme.c.outline : "transparent"))
                opacity: win.asking ? 1 : 0.6

                // Tiembla cuando la contraseña está mal.
                transform: Translate {
                    id: shakeOffset
                }

                SequentialAnimation {
                    id: shake
                    loops: 1
                    NumberAnimation {
                        target: shakeOffset
                        property: "x"
                        to: -10
                        duration: 50
                    }
                    NumberAnimation {
                        target: shakeOffset
                        property: "x"
                        to: 10
                        duration: 70
                    }
                    NumberAnimation {
                        target: shakeOffset
                        property: "x"
                        to: -6
                        duration: 60
                    }
                    NumberAnimation {
                        target: shakeOffset
                        property: "x"
                        to: 0
                        duration: 60
                    }
                }

                Icon {
                    id: keyIcon
                    anchors.verticalCenter: parent.verticalCenter
                    x: 16
                    name: "key"
                    size: 20
                    color: win.wrong ? Theme.c.accent2 : Theme.c.textDim
                }

                TextInput {
                    id: input

                    anchors.left: keyIcon.right
                    anchors.leftMargin: 12
                    anchors.right: parent.right
                    anchors.rightMargin: 16
                    anchors.verticalCenter: parent.verticalCenter
                    enabled: win.asking
                    // Oculta, salvo que polkit pida lo contrario.
                    echoMode: win.flow && win.flow.responseVisible ? TextInput.Normal : TextInput.Password
                    passwordCharacter: "•"
                    color: Theme.c.text
                    selectionColor: Theme.c.accent
                    selectedTextColor: Theme.c.onAccent
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 22 : 16
                    clip: true
                    Keys.onReturnPressed: win.submit()
                    Keys.onEnterPressed: win.submit()
                    Keys.onEscapePressed: win.cancel()

                    Text {
                        visible: input.text === ""
                        anchors.verticalCenter: parent.verticalCenter
                        text: win.flow && win.flow.inputPrompt && !/^password:?\s*$/i.test(win.flow.inputPrompt) ? win.flow.inputPrompt : "Contraseña"
                        color: Theme.c.textDim
                        font: input.font
                    }
                }
            }

            Text {
                visible: win.wrong
                width: parent.width
                text: "Contraseña incorrecta. Probá de nuevo."
                color: Theme.c.accent2
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 18 : 13
                wrapMode: Text.Wrap
            }

            // Otros mensajes de polkit (en el color de error si son un error).
            Text {
                visible: text !== "" && !win.wrong
                width: parent.width
                text: win.flow ? win.flow.supplementaryMessage : ""
                color: win.flow && win.flow.supplementaryIsError ? Theme.c.accent2 : Theme.c.textDim
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 18 : 13
                wrapMode: Text.Wrap
            }

            Row {
                anchors.right: parent.right
                spacing: 8

                Button {
                    text: "Cancelar"
                    onClicked: win.cancel()
                }

                Button {
                    text: "Autorizar"
                    icon: "check"
                    filled: true
                    enabled: win.asking
                    onClicked: win.submit()
                }
            }
        }
    }
}
