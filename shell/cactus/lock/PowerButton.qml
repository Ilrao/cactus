import QtQuick
import qs.theme
import qs.common

// Suspender, reiniciar o apagar. Reiniciar y apagar piden confirmación.
Item {
    id: root

    property var auth: LockState
    required property string action
    required property string label
    required property string confirmLabel
    required property string icon

    readonly property bool armed: root.auth.armed === action

    implicitWidth: content.implicitWidth + (Theme.pixel ? 32 : 40)
    implicitHeight: Theme.pixel ? 44 : 48

    Rectangle {
        visible: Theme.pixel
        x: Theme.shadowOffset / 2
        y: Theme.shadowOffset / 2
        width: parent.width
        height: parent.height
        color: Theme.c.shadow
    }

    Rectangle {
        anchors.fill: parent
        radius: Theme.radius(height / 2)
        color: root.armed ? Theme.c.accent2 : (Theme.pixel ? Theme.c.surface : Theme.c.surfaceHigh)
        border.width: Theme.border
        border.color: Theme.c.outline
    }

    Row {
        id: content
        anchors.centerIn: parent
        spacing: 8

        Icon {
            anchors.verticalCenter: parent.verticalCenter
            name: root.icon
            size: 20
            color: root.armed ? Theme.c.onAccent : Theme.c.text
        }

        Text {
            anchors.verticalCenter: parent.verticalCenter
            text: root.armed ? root.confirmLabel : root.label
            color: root.armed ? Theme.c.onAccent : Theme.c.text
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 22 : 15
            font.weight: Font.Medium
        }
    }

    MouseArea {
        anchors.fill: parent
        cursorShape: Qt.PointingHandCursor
        onClicked: root.auth.power(root.action)
    }
}
