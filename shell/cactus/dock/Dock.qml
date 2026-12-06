import QtQuick
import Quickshell
import Quickshell.Wayland
import qs.theme
import qs.config
import qs.common
import qs.launcher

// Dock: apps fijadas y las que están abiertas. Un punto marca las que
// corren; clic abre la app o trae su ventana.
//
// Según Ajustes → Dock: siempre a la vista (reserva su lugar),
// automático (aparece al llevar el mouse al borde de abajo y no le saca
// lugar a las ventanas) u oculto.
PanelWindow {
    id: dock

    required property var modelData
    screen: modelData

    readonly property bool auto: Config.dockMode === "auto"
    readonly property bool hiddenMode: Config.dockMode === "hidden"
    readonly property int itemSize: Config.dockSize === "small" ? 44 : (Config.dockSize === "large" ? 68 : 56)

    // En automático la ventana sigue ahí, escondida, para notar el mouse en el borde.
    visible: dock.auto || reveal.active
    anchors.bottom: true
    implicitWidth: pill.implicitWidth + 24
    implicitHeight: itemSize + 40
    exclusiveZone: dock.auto || dock.hiddenMode ? 0 : implicitHeight - 12
    color: "transparent"

    // Automático: aparece con el mouse encima y se va un rato después.
    property bool peek: false

    Timer {
        id: leave
        interval: 600
        onTriggered: dock.peek = false
    }

    Reveal {
        id: reveal
        item: dock.contentItem
        open: !dock.hiddenMode && (!dock.auto || dock.peek)
        distance: dock.implicitHeight
    }

    // Escondido, solo el borde de abajo recibe el mouse: lo demás pasa a
    // las ventanas.
    mask: Region {
        item: hit
    }

    Item {
        id: hit
        anchors.bottom: parent.bottom
        width: parent.width
        height: reveal.open ? parent.height : 6
    }

    Item {
        anchors.fill: parent

        HoverHandler {
            onHoveredChanged: {
                if (hovered) {
                    leave.stop();
                    dock.peek = true;
                } else {
                    leave.restart();
                }
            }
        }
    }

    // Une las apps fijadas con las ventanas abiertas, sin repetir.
    readonly property var items: {
        const out = [];
        const seen = {};
        for (const app of Config.pinned) {
            const entry = Config.findApp(app.id, app.name);
            if (!entry || seen[entry.id])
                continue;
            seen[entry.id] = true;
            out.push({
                entry: entry,
                appId: ""
            });
        }
        for (const t of ToplevelManager.toplevels.values) {
            const entry = DesktopEntries.heuristicLookup(t.appId);
            const key = entry ? entry.id : t.appId;
            if (seen[key])
                continue;
            seen[key] = true;
            out.push({
                entry: entry,
                appId: t.appId
            });
        }
        return out;
    }

    Pill {
        id: pill
        anchors.centerIn: parent
        padding: 12
        opacity: reveal.opacity
        transform: Translate {
            y: reveal.shift
        }

        Repeater {
            model: dock.items

            delegate: DockItem {
                required property var modelData
                entry: modelData.entry
                appId: modelData.appId
                size: dock.itemSize
            }
        }

        Rectangle {
            visible: dock.items.length > 0
            anchors.verticalCenter: parent.verticalCenter
            width: Theme.hard ? 4 : 2
            height: dock.itemSize * 0.64
            radius: Theme.radius(1)
            color: Theme.c.outline
        }

        // Buscador de apps.
        Rectangle {
            id: apps

            width: dock.itemSize
            height: dock.itemSize
            radius: Theme.radius(appsArea.containsMouse ? dock.itemSize / 2 : dock.itemSize * 0.36)
            color: Theme.hard ? Theme.c.accent2 : Theme.c.accent
            border.width: Theme.border
            border.color: Theme.c.outline

            Behavior on radius {
                NumberAnimation {
                    duration: Theme.animMs
                    easing.type: Easing.OutBack
                }
            }

            Icon {
                anchors.centerIn: parent
                name: "apps"
                size: dock.itemSize * 0.5
                filled: true
                color: Theme.c.onAccent
            }

            MouseArea {
                id: appsArea
                anchors.fill: parent
                hoverEnabled: true
                cursorShape: Qt.PointingHandCursor
                onClicked: LauncherState.show()
            }
        }
    }

    // Carga el IPC del dock (los singletons se crean al usarlos).
    readonly property var ipc: DockState
}
