import QtQuick
import Quickshell
import qs.theme

// Lo que se ve en cada pantalla mientras está bloqueada. El campo de
// contraseña real está oculto; cada estilo dibuja el suyo.
Item {
    id: root

    SystemClock {
        id: clock
        precision: SystemClock.Minutes
    }

    readonly property string hours: Qt.formatDateTime(clock.date, "HH")
    readonly property string minutes: Qt.formatDateTime(clock.date, "mm")
    readonly property string day: {
        const d = clock.date.toLocaleDateString(Qt.locale(), "dddd d 'de' MMMM");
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
        readOnly: LockState.busy

        onTextChanged: if (LockState.input !== text)
            LockState.input = text
        onAccepted: LockState.submit()
        Keys.onEscapePressed: LockState.input = ""

        Connections {
            target: LockState

            function onInputChanged() {
                if (field.text !== LockState.input)
                    field.text = LockState.input;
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
            hours: root.hours
            minutes: root.minutes
            day: root.day
            onFocusField: field.forceActiveFocus()
        }
    }

    Component {
        id: pixelLook

        LockPixel {
            hours: root.hours
            minutes: root.minutes
            day: root.day
            onFocusField: field.forceActiveFocus()
        }
    }
}
