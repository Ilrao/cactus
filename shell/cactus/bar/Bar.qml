import QtQuick
import Quickshell
import qs.theme

// Barra superior: escritorios, reloj y estado.
PanelWindow {
    id: bar

    required property var modelData
    screen: modelData

    anchors {
        top: true
        left: true
        right: true
    }
    implicitHeight: 64
    exclusiveZone: implicitHeight
    color: "transparent"

    Workspaces {
        screen: bar.modelData
        anchors.left: parent.left
        anchors.leftMargin: 16
        anchors.verticalCenter: parent.verticalCenter
    }

    Clock {
        anchors.centerIn: parent
    }

    Status {
        anchors.right: parent.right
        anchors.rightMargin: 16
        anchors.verticalCenter: parent.verticalCenter
    }
}
