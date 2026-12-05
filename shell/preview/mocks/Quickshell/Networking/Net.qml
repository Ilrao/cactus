import QtQml
QtObject {
    property string name
    property real signalStrength
    property int security
    property bool connected
    property bool known
    property int state: connected ? 2 : 4
    property bool stateChanging: false
    signal connectionFailed(int reason)
    function connect() {}
    function disconnect() {}
    function forget() {}
    function connectWithPsk(psk) {}
}
