import QtQuick
import Quickshell
import qs.theme
import qs.common

// Lo que se ve en cada pantalla mientras está bloqueada. El campo de
// contraseña real está oculto; cada estilo dibuja el suyo.
Item {
    id: root

    // El bloqueo (LockState) o la pantalla de inicio (GreeterState).
    property var auth: LockState
    property bool greeter: false

    SystemClock {
        id: clock
        precision: SystemClock.Minutes
    }

    readonly property string hours: Qt.formatDateTime(clock.date, "HH")
    readonly property string minutes: Qt.formatDateTime(clock.date, "mm")
    readonly property string day: {
        const d = clock.date.toLocaleDateString(I18n.locale, I18n.tr("dddd d 'de' MMMM"));
        return d.charAt(0).toUpperCase() + d.slice(1);
    }

    TextInput {
        id: field

        // Invisible pero visible para Qt: un Item con visible: false no
        // recibe el teclado.
        width: 1
        height: 1
        opacity: 0
        focus: true
        echoMode: TextInput.Password
        maximumLength: 256
        readOnly: root.auth.busy

        onTextChanged: if (root.auth.input !== text)
            root.auth.input = text
        onAccepted: root.auth.submit()
        Keys.onEscapePressed: root.auth.input = ""
        // Pantalla de inicio: flechas arriba y abajo cambian de usuario.
        Keys.onUpPressed: if (root.greeter)
            root.auth.switchUser(-1)
        Keys.onDownPressed: if (root.greeter)
            root.auth.switchUser(1)

        Connections {
            target: root.auth

            function onInputChanged() {
                if (field.text !== root.auth.input)
                    field.text = root.auth.input;
            }
        }
    }

    // Clic en cualquier lado: el teclado vuelve al campo de contraseña.
    MouseArea {
        anchors.fill: parent
        onClicked: field.forceActiveFocus()
    }

    Loader {
        anchors.fill: parent
        sourceComponent: Theme.pixel ? pixelLook : m3Look
    }

    Component {
        id: m3Look

        LockM3 {
            auth: root.auth
            greeter: root.greeter
            hours: root.hours
            minutes: root.minutes
            day: root.day
            onFocusField: field.forceActiveFocus()
        }
    }

    Component {
        id: pixelLook

        LockPixel {
            auth: root.auth
            greeter: root.greeter
            hours: root.hours
            minutes: root.minutes
            day: root.day
            onFocusField: field.forceActiveFocus()
        }
    }
}
