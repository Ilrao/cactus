import QtQuick
import Quickshell
import qs.theme
import qs.config
import qs.common
import qs.launcher
import qs.panel

// Botones redondos de la barra: launcher, cambiar diseño, Ajustes, energía
// y Tuna. Cada uno con su color; al pasar el mouse, el círculo se vuelve un
// cuadrado redondeado (Material). Juntos en un grupo van sin píldora.
BarModule {
    id: root

    // Lo pone la barra: true si el grupo es solo de botones (sin píldora).
    property bool round: false
    readonly property var info: BarCatalog.module(root.moduleId)
    readonly property int size: root.round ? BarCatalog.pillHeight : BarCatalog.pillHeight - 8

    // Fondo y color del ícono de cada botón.
    readonly property var colors: ({
            launcher: [Theme.c.accentContainer, Theme.c.onAccentContainer],
            layout: [Theme.mix(Theme.c.surfaceHighest, Theme.c.accent, 0.25), Theme.c.text],
            settings: [Theme.c.surfaceHighest, Theme.c.text],
            control: [Theme.mix(Theme.c.surfaceHighest, Theme.c.accent2, 0.3), Theme.c.text],
            power: [Theme.c.accent2, Theme.c.onAccent],
            tuna: [Theme.c.accent, Theme.c.onAccent]
        })[root.moduleId] ?? [Theme.c.surfaceHighest, Theme.c.text]

    implicitWidth: root.size
    implicitHeight: root.size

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
        case "control":
            root.openPanel("control");
            break;
        case "layout":
            BarCatalog.setMode(BarCatalog.mode === "island" ? "split" : "island");
            break;
        case "power":
            // Por IPC: así la barra no depende del módulo del menú.
            Quickshell.execDetached(["qs", "-c", "cactus", "ipc", "call", "power", "show"]);
            break;
        }
    }

    Rectangle {
        anchors.fill: parent
        radius: Theme.radius(area.containsMouse ? Math.round(height * 0.3) : height / 2)
        color: root.colors[0]
        border.width: Theme.hard ? 2 : 0
        border.color: Theme.c.outline

        Behavior on radius {
            NumberAnimation {
                duration: Theme.animMs
                easing.type: Easing.OutBack
            }
        }
    }

    Icon {
        anchors.centerIn: parent
        name: root.moduleId === "layout" ? (BarCatalog.mode === "island" ? "view_agenda" : "splitscreen_top") : (root.info?.icon ?? "")
        size: Math.round(root.size * 0.55)
        filled: true
        color: root.colors[1]
    }

    MouseArea {
        id: area
        anchors.fill: parent
        hoverEnabled: true
        cursorShape: Qt.PointingHandCursor
        onClicked: root.run()
    }
}
