import QtQml
QtObject {
    property string path
    property bool watchChanges
    property string _text: ""
    signal loaded()
    signal fileChanged()
    signal loadFailed(var error)
    function text() { return _text; }
    function reload() { _load(); }
    function setText(t) { _text = t; }
    function _load() {
        const x = new XMLHttpRequest();
        x.open("GET", "file://" + path, false);
        x.send();
        _text = x.responseText;
        loaded();
    }
    Component.onCompleted: _load()
}
