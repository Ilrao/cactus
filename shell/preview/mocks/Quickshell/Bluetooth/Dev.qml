import QtQml
QtObject {
    property string name
    property string deviceName: name
    property string icon
    property string address: "4C:87:5D:12:A0:3F"
    property bool paired
    property bool bonded: paired
    property bool connected
    property bool pairing: false
    property int state: connected ? 1 : 0
    property bool trusted: paired
    property bool batteryAvailable: battery >= 0
    property real battery: -1
    function connect() {}
    function disconnect() {}
    function pair() {}
    function cancelPair() {}
    function forget() {}
}
