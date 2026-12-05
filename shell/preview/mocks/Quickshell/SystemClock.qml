import QtQuick
QtObject {
    enum Precision { None, Hours, Minutes, Seconds }
    property int precision
    property var date: new Date(2026, 11, 5, 21, 40)
}
