pragma Singleton
import QtQuick
// Simulación de greetd: la contraseña correcta es "cactus". launch() guarda
// lo pedido en lastLaunch.
QtObject {
    property bool available: true
    property string user: ""
    property var lastLaunch: []
    signal authMessage(string message, bool error, bool responseRequired, bool echoResponse)
    signal authFailure(string message)
    signal readyToLaunch()
    signal launched()
    signal error(string error)
    function createSession(u) { user = u; authMessage("Password: ", false, true, false); }
    function respond(r) { if (r === "cactus") readyToLaunch(); else authFailure("Authentication failure"); }
    function cancelSession() { user = ""; }
    function launch(cmd) { lastLaunch = cmd; launched(); }
}
