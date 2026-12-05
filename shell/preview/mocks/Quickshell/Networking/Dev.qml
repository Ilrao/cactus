import QtQml
QtObject {
    property int type
    property string name
    property bool connected
    property bool scannerEnabled
    property var networks: ({ values: [] })
}
