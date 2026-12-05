import QtQuick
import qs.theme

// Interruptor. En Material 3 Expressive la perilla crece al encenderse; en
// Pixel Art es un bloque que salta de lado.
Rectangle {
    id: root

    property bool checked: false
    signal toggled(bool checked)

    width: Theme.pixel ? 60 : 52
    height: Theme.pixel ? 28 : 32
    radius: Theme.radius(16)
    color: checked ? Theme.c.accent : Theme.c.surfaceHighest
    border.width: Theme.pixel ? Theme.border : (checked ? 0 : 2)
    border.color: Theme.c.outline

    Rectangle {
        anchors.verticalCenter: parent.verticalCenter
        x: root.checked ? parent.width - width - (Theme.pixel ? 4 : 6) : (Theme.pixel ? 4 : 6)
        width: Theme.pixel ? 16 : (root.checked ? 22 : 16)
        height: width
        radius: Theme.radius(width / 2)
        color: root.checked ? Theme.c.onAccent : Theme.c.textDim

        Behavior on x {
            NumberAnimation {
                duration: Theme.animMs
                easing.type: Easing.OutBack
            }
        }
    }

    MouseArea {
        anchors.fill: parent
        anchors.margins: -6
        cursorShape: Qt.PointingHandCursor
        onClicked: root.toggled(!root.checked)
    }
}
