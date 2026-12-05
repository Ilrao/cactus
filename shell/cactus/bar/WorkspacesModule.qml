import QtQuick
import Quickshell
import Quickshell.WindowManager
import qs.theme

// Escritorios de Niri (protocolo ext-workspace); clic para ir a uno.
// Píldoras: el activo se estira; Números: cada uno con el suyo; Puntos:
// todos iguales, el activo en color.
BarModule {
    id: root

    readonly property string style: root.styleOverride || BarCatalog.moduleStyle("workspaces")
    readonly property var sets: {
        const projection = WindowManager.screenProjection(root.screen);
        if (!projection)
            return [];
        return projection.windowsets.filter(w => w.shouldDisplay).sort((a, b) => (a.coordinates[0] ?? 0) - (b.coordinates[0] ?? 0));
    }

    implicitWidth: row.implicitWidth
    implicitHeight: 24

    Row {
        id: row
        anchors.verticalCenter: parent.verticalCenter
        spacing: root.style === "numbers" ? 4 : 6

        Repeater {
            model: root.sets

            delegate: Rectangle {
                required property var modelData
                required property int index
                readonly property bool active: modelData.active

                anchors.verticalCenter: parent.verticalCenter
                width: root.style === "numbers" ? (active ? 26 : 20) : (root.style === "pills" && active && !Theme.pixel ? 24 : 9)
                height: root.style === "numbers" ? 20 : 9
                radius: Theme.radius(height / 2)
                color: active ? Theme.c.accent : (modelData.urgent ? Theme.c.accent2 : (root.style === "numbers" ? "transparent" : Theme.mix(root.fgDim, root.inNotch ? Theme.notch : Theme.c.surface, 0.35)))

                Behavior on width {
                    NumberAnimation {
                        duration: Theme.animMs
                        easing.type: Easing.OutBack
                    }
                }

                Text {
                    visible: root.style === "numbers"
                    anchors.centerIn: parent
                    text: String(parent.index + 1)
                    color: parent.active ? Theme.c.onAccent : root.fgDim
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 17 : 12
                    font.weight: Font.DemiBold
                }

                MouseArea {
                    anchors.fill: parent
                    anchors.margins: -4
                    cursorShape: Qt.PointingHandCursor
                    onClicked: if (parent.modelData.canActivate)
                        parent.modelData.activate()
                }
            }
        }
    }
}
