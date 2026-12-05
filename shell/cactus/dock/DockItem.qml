import QtQuick
import Quickshell
import Quickshell.Wayland
import qs.theme

Item {
    id: root

    property var entry: null
    property string appId: ""

    // Ventanas abiertas de esta app.
    readonly property var windows: ToplevelManager.toplevels.values.filter(t => {
        if (root.appId !== "")
            return t.appId === root.appId;
        const e = DesktopEntries.heuristicLookup(t.appId);
        return e && root.entry && e.id === root.entry.id;
    })
    readonly property bool running: windows.length > 0
    readonly property bool focused: windows.some(t => t.activated)

    width: 56
    height: 56

    Rectangle {
        anchors.fill: parent
        // Material: la app enfocada pasa de cuadrado redondeado a círculo.
        radius: Theme.radius(root.focused ? 28 : 18)
        color: root.focused ? Theme.c.accentContainer : Theme.c.surfaceHigh
        border.width: Theme.border
        border.color: root.focused && Theme.pixel ? Theme.c.accent : Theme.c.outline

        Behavior on radius {
            NumberAnimation {
                duration: Theme.animMs
                easing.type: Easing.OutBack
            }
        }

        Image {
            anchors.centerIn: parent
            width: 32
            height: 32
            sourceSize: Qt.size(64, 64)
            smooth: !Theme.pixel
            source: Quickshell.iconPath(root.entry?.icon ?? root.appId, "application-x-executable")
        }
    }

    // Indicador de app abierta.
    Rectangle {
        visible: root.running
        anchors.horizontalCenter: parent.horizontalCenter
        anchors.top: parent.bottom
        anchors.topMargin: 4
        width: Theme.pixel ? 8 : 6
        height: Theme.pixel ? 4 : 6
        radius: Theme.radius(3)
        color: Theme.c.accent
    }

    MouseArea {
        anchors.fill: parent
        cursorShape: Qt.PointingHandCursor
        onClicked: {
            if (root.running) {
                // Si ya está enfocada, pasa a la siguiente ventana de la app.
                const i = root.windows.findIndex(t => t.activated);
                root.windows[(i + 1) % root.windows.length].activate();
            } else if (root.entry) {
                root.entry.execute();
            }
        }
    }
}
