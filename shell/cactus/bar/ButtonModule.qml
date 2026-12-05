import QtQuick
import Quickshell
import qs.theme
import qs.config
import qs.common
import qs.launcher
import qs.panel

// Botones de la barra: Tuna, launcher, Ajustes y menú de energía. Solo en
// su píldora, Tuna es un botón redondo de color de acento; los demás, un
// ícono.
BarModule {
    id: root

    // Lo pone la barra: true si el botón va sin píldora.
    property bool bare: false
    readonly property var info: BarCatalog.module(root.moduleId)

    // Suelto, del alto de las píldoras de la barra.
    implicitWidth: root.bare ? BarCatalog.pillHeight : 24
    implicitHeight: root.bare ? BarCatalog.pillHeight : 24

    function run() {
        switch (root.moduleId) {
        case "tuna":
            Quickshell.execDetached(Config.tuna);
            break;
        case "launcher":
            LauncherState.show();
            break;
        case "settings":
            PanelState.show("");
            break;
        case "power":
            // Por IPC: así la barra no depende del módulo del menú.
            Quickshell.execDetached(["qs", "-c", "cactus", "ipc", "call", "power", "show"]);
            break;
        }
    }

    Rectangle {
        visible: root.bare
        anchors.fill: parent
        radius: Theme.radius(area.containsMouse ? Math.round(height * 0.32) : height / 2)
        color: Theme.c.accent
        border.width: Theme.border
        border.color: Theme.c.outline

        // Material: al pasar el mouse, el círculo se vuelve un cuadrado redondeado.
        Behavior on radius {
            NumberAnimation {
                duration: Theme.animMs
                easing.type: Easing.OutBack
            }
        }
    }

    Icon {
        anchors.centerIn: parent
        name: root.info?.icon ?? ""
        size: root.bare ? 24 : 20
        filled: root.bare
        color: root.bare ? Theme.c.onAccent : (area.containsMouse ? Theme.c.accent : Theme.c.text)
    }

    MouseArea {
        id: area
        anchors.fill: parent
        anchors.margins: root.bare ? 0 : -6
        hoverEnabled: true
        cursorShape: Qt.PointingHandCursor
        onClicked: root.run()
    }
}
