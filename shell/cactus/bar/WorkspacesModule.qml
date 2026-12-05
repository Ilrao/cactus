import QtQuick
import Quickshell
import Quickshell.WindowManager
import qs.theme

// Escritorios de Niri (protocolo ext-workspace). El activo es una píldora
// ancha; clic para ir a uno. Con "Mostrar números", cada uno con el suyo.
BarModule {
    id: root

    readonly property bool numbers: BarCatalog.option("workspaces", "numbers")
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
        spacing: 8

        Repeater {
            model: root.sets

            delegate: Rectangle {
                required property var modelData
                required property int index

                anchors.verticalCenter: parent.verticalCenter
                width: root.numbers ? (modelData.active && !Theme.pixel ? 40 : 24) : (modelData.active && !Theme.pixel ? 44 : 16)
                height: root.numbers ? 24 : 16
                radius: Theme.radius(height / 2)
                color: modelData.active ? Theme.c.accent : (modelData.urgent ? Theme.c.accent2 : Theme.c.surfaceHighest)

                Behavior on width {
                    NumberAnimation {
                        duration: Theme.animMs
                        easing.type: Easing.OutBack
                    }
                }

                Text {
                    visible: root.numbers
                    anchors.centerIn: parent
                    text: String(parent.index + 1)
                    color: parent.modelData.active ? Theme.c.onAccent : Theme.c.textDim
                    font.family: Theme.fontDisplay
                    font.pixelSize: Theme.pixel ? 10 : 13
                    font.weight: Font.DemiBold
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
}
