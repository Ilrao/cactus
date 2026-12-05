import QtQml
// Simulación: nunca autentica.
QtObject {
    property string config
    property string configDirectory
    property string user
    property string message
    property bool messageIsError
    property bool responseRequired
    signal pamMessage
    signal completed(int result)
    function start() { return false; }
    function abort() {}
    function respond(text) {}
}
