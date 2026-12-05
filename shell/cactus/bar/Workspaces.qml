import QtQuick
import Quickshell
import Quickshell.WindowManager
import qs.theme
import qs.common

// Escritorios de Niri (protocolo ext-workspace). El activo es una píldora
// ancha; clic para ir a uno.
Pill {
    id: root

    required property var screen

    readonly property var sets: {
        const projection = WindowManager.screenProjection(root.screen);
        if (!projection)
            return [];
        return projection.windowsets.filter(w => w.shouldDisplay).sort((a, b) => (a.coordinates[0] ?? 0) - (b.coordinates[0] ?? 0));
    }

    spacing: 8

    Repeater {
        model: root.sets

        delegate: Rectangle {
            required property var modelData

            anchors.verticalCenter: parent.verticalCenter
            width: modelData.active && !Theme.pixel ? 44 : 16
            height: 16
            radius: Theme.radius(8)
            color: modelData.active ? Theme.c.accent : (modelData.urgent ? Theme.c.accent2 : Theme.c.surfaceHighest)

            Behavior on width {
                NumberAnimation {
                    duration: Theme.animMs
                    easing.type: Easing.OutBack
                }
            }

            MouseArea {
                anchors.fill: parent
                anchors.margins: -6
                cursorShape: Qt.PointingHandCursor
                onClicked: if (parent.modelData.canActivate)
                    parent.modelData.activate()
            }
        }
    }
}
