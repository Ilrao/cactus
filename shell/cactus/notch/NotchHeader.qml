import QtQuick
import qs.theme
import qs.common

// El título de un panel del notch, con un interruptor opcional (Wi-Fi,
// Bluetooth).
Item {
    id: root

    property string text
    property bool hasSwitch: false
    property bool checked: false
    signal toggled(bool on)

    width: parent ? parent.width : 300
    height: 40

    Text {
        anchors.verticalCenter: parent.verticalCenter
        x: 4
        text: root.text
        color: Theme.notchFg
        font.family: Theme.pixel ? Theme.fontDisplay : Theme.fontBody
        font.pixelSize: Theme.pixel ? 12 : 15
        font.weight: Font.Medium
    }

    Switch {
        visible: root.hasSwitch
        anchors.verticalCenter: parent.verticalCenter
        anchors.right: parent.right
        checked: root.checked
        onToggled: on => root.toggled(on)
    }
}
