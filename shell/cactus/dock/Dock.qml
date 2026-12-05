import QtQuick
import Quickshell
import Quickshell.Wayland
import qs.theme
import qs.config
import qs.common

// Dock: apps fijadas y las que están abiertas. Un punto marca las que
// corren; clic abre la app o trae su ventana.
PanelWindow {
    id: dock

    required property var modelData
    screen: modelData

    anchors.bottom: true
    implicitWidth: pill.implicitWidth + 24
    implicitHeight: 96
    exclusiveZone: implicitHeight - 12
    color: "transparent"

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

        Repeater {
            model: dock.items

            delegate: DockItem {
                required property var modelData
                entry: modelData.entry
                appId: modelData.appId
            }
        }

        Rectangle {
            visible: dock.items.length > 0
            anchors.verticalCenter: parent.verticalCenter
            width: Theme.pixel ? 4 : 2
            height: 36
            radius: Theme.radius(1)
            color: Theme.pixel ? Theme.c.outline : Theme.c.outline
        }

        // Buscador de apps.
        Rectangle {
            width: 56
            height: 56
            radius: Theme.radius(20)
            color: Theme.pixel ? Theme.c.accent2 : Theme.c.accent
            border.width: Theme.border
            border.color: Theme.c.outline

            Grid {
                anchors.centerIn: parent
                columns: 2
                spacing: 4

                Repeater {
                    model: 4

                    Rectangle {
                        width: 9
                        height: 9
                        radius: Theme.radius(2)
                        color: Theme.c.onAccent
                    }
                }
            }

            MouseArea {
                anchors.fill: parent
                cursorShape: Qt.PointingHandCursor
                onClicked: Quickshell.execDetached(Config.launcher)
            }
        }
    }
}
