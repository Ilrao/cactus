import QtQuick
import qs.theme
import qs.common

// El formulario que pide la contraseña de polkit: candado, qué se pide y
// para qué usuario, el campo y los botones. Lo usan la ventana de polkit
// (AuthDialog) y el launcher cuando instala un paquete. Enter autoriza, Esc
// cancela; si la contraseña está mal, el campo se pone rojo, tiembla y lo
// dice. La contraseña va directo del campo a polkit y el campo se borra.
// Diseño de foo-shell (oarpy/foo-shell, MIT).
Column {
    id: form

    property var flow: PolkitState.flow
    // Lo que se muestra en lugar del mensaje de polkit (el launcher dice qué
    // paquete instala).
    property string detail: ""

    readonly property bool asking: !!form.flow && form.flow.isResponseRequired
    readonly property bool wrong: !!form.flow && form.flow.failed

    spacing: 14

    function submit() {
        if (!form.asking)
            return;
        const answer = input.text;
        // Se borra antes de seguir: la contraseña no queda en el campo.
        input.text = "";
        form.flow.submit(answer);
    }

    function cancel() {
        input.text = "";
        if (form.flow)
            form.flow.cancelAuthenticationRequest();
    }

    function focusInput() {
        input.text = "";
        input.forceActiveFocus();
    }

    // Cada vez que polkit pide la contraseña (la primera o un nuevo intento),
    // el campo arranca vacío y con el foco.
    Connections {
        target: form.flow
        ignoreUnknownSignals: true

        function onIsResponseRequiredChanged() {
            input.text = "";
            if (form.asking && form.visible)
                input.forceActiveFocus();
        }

        function onFailedChanged() {
            if (form.wrong)
                shake.restart();
        }
    }

    // Candado, título y qué se pide.
    Row {
        width: parent.width
        spacing: 14

        Rectangle {
            width: 44
            height: 44
            radius: Theme.radius(22)
            color: Theme.c.accentContainer
            border.width: Theme.hard ? 2 : 0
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
                text: I18n.tr("Se necesita autorización")
                color: Theme.c.text
                font.family: Theme.fontDisplay
                font.pixelSize: Theme.pixel ? 13 : 17
                font.weight: Font.DemiBold
                wrapMode: Text.Wrap
            }

            // Lo escribe la app que pidió el permiso, y para qué usuario.
            Text {
                width: parent.width
                text: {
                    const f = form.flow;
                    if (!f)
                        return form.detail;
                    const who = f.selectedIdentity ? f.selectedIdentity.displayName || f.selectedIdentity.string : "";
                    return (form.detail || f.message) + (who ? I18n.tr(" · usuario «%1»").arg(who.replace(/^unix-user:/, "")) : "");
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
        height: Theme.hard ? 46 : 52
        radius: Theme.radius(16)
        color: Theme.hard ? Theme.c.bg : Theme.c.surfaceHigh
        border.width: Theme.hard ? Theme.border : 2
        border.color: form.wrong ? Theme.c.accent2 : (input.activeFocus ? Theme.c.accent : (Theme.hard ? Theme.c.outline : "transparent"))
        opacity: form.asking ? 1 : 0.6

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
            color: form.wrong ? Theme.c.accent2 : Theme.c.textDim
        }

        TextInput {
            id: input

            anchors.left: keyIcon.right
            anchors.leftMargin: 12
            anchors.right: parent.right
            anchors.rightMargin: 16
            anchors.verticalCenter: parent.verticalCenter
            enabled: form.asking
            // Oculta, salvo que polkit pida lo contrario.
            echoMode: form.flow && form.flow.responseVisible ? TextInput.Normal : TextInput.Password
            passwordCharacter: "•"
            color: Theme.c.text
            selectionColor: Theme.c.accent
            selectedTextColor: Theme.c.onAccent
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 22 : 16
            clip: true
            Keys.onReturnPressed: form.submit()
            Keys.onEnterPressed: form.submit()
            Keys.onEscapePressed: form.cancel()

            Text {
                visible: input.text === ""
                anchors.verticalCenter: parent.verticalCenter
                text: form.flow && form.flow.inputPrompt && !/^password:?\s*$/i.test(form.flow.inputPrompt) ? form.flow.inputPrompt : I18n.tr("Contraseña")
                color: Theme.c.textDim
                font: input.font
            }
        }
    }

    Text {
        visible: form.wrong
        width: parent.width
        text: I18n.tr("Contraseña incorrecta. Probá de nuevo.")
        color: Theme.c.accent2
        font.family: Theme.fontBody
        font.pixelSize: Theme.pixel ? 18 : 13
        wrapMode: Text.Wrap
    }

    // Otros mensajes de polkit (en el color de error si son un error).
    Text {
        visible: text !== "" && !form.wrong
        width: parent.width
        text: form.flow ? form.flow.supplementaryMessage : ""
        color: form.flow && form.flow.supplementaryIsError ? Theme.c.accent2 : Theme.c.textDim
        font.family: Theme.fontBody
        font.pixelSize: Theme.pixel ? 18 : 13
        wrapMode: Text.Wrap
    }

    Row {
        anchors.right: parent.right
        spacing: 8

        Button {
            text: I18n.tr("Cancelar")
            onClicked: form.cancel()
        }

        Button {
            text: I18n.tr("Autorizar")
            icon: "check"
            filled: true
            enabled: form.asking
            onClicked: form.submit()
        }
    }
}
