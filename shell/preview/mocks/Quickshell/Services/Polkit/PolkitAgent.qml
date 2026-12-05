import QtQuick
import Quickshell
// Simulación: Quickshell.previewPolkit decide si hay un pedido en curso
// ("ask": pide la contraseña; "wrong": después de una contraseña mal).
// submit() guarda lo enviado en Quickshell.polkitAnswers.
QtObject {
    property bool isRegistered: true
    readonly property bool isActive: Quickshell.previewPolkit !== ""
    property QtObject flow: Quickshell.previewPolkit === "" ? null : fake

    property QtObject fake: QtObject {
        property string message: "Autenticación necesaria para ejecutar «/usr/bin/pacman -S --needed zen-browser-bin» como superusuario"
        property string iconName: "dialog-password"
        property var selectedIdentity: ({ displayName: "ana", string: "unix-user:ana" })
        property bool isResponseRequired: true
        property string inputPrompt: "Password: "
        property bool responseVisible: false
        property string supplementaryMessage: ""
        property bool supplementaryIsError: false
        property bool isCompleted: false
        property bool failed: Quickshell.previewPolkit === "wrong"
        function submit(value) { Quickshell.polkitAnswers = Quickshell.polkitAnswers.concat([value]); }
        function cancelAuthenticationRequest() { Quickshell.previewPolkit = ""; }
    }
}
