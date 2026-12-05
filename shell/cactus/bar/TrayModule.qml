import QtQuick
import Quickshell
import Quickshell.Services.SystemTray
import qs.theme

// Bandeja del sistema: los íconos de las apps que corren en segundo plano.
// Clic izquierdo: la app (o su menú, si solo tiene menú); clic derecho: su
// menú; rueda: lo que la app haga con ella.
BarModule {
    id: root

    readonly property var items: SystemTray.items.values

    shown: root.items.length > 0
    implicitWidth: row.implicitWidth
    implicitHeight: 24

    Row {
        id: row
        anchors.verticalCenter: parent.verticalCenter
        spacing: 10

        Repeater {
            model: root.items

            delegate: Item {
                id: entry

                required property var modelData

                anchors.verticalCenter: parent.verticalCenter
                width: 20
                height: 20

                Image {
                    anchors.fill: parent
                    sourceSize: Qt.size(40, 40)
                    smooth: !Theme.pixel
                    source: entry.modelData.icon
                }

                MouseArea {
                    anchors.fill: parent
                    anchors.margins: -4
                    acceptedButtons: Qt.LeftButton | Qt.RightButton | Qt.MiddleButton
                    cursorShape: Qt.PointingHandCursor
                    onClicked: mouse => {
                        const it = entry.modelData;
                        const menu = mouse.button === Qt.RightButton || it.onlyMenu;
                        if (menu && it.hasMenu && root.barWindow) {
                            const p = entry.mapToItem(null, 0, entry.height + 8);
                            it.display(root.barWindow, p.x, p.y);
                        } else if (mouse.button === Qt.MiddleButton) {
                            it.secondaryActivate();
                        } else {
                            it.activate();
                        }
                    }
                    onWheel: wheel => entry.modelData.scroll(wheel.angleDelta.y, false)
                }
            }
        }
    }
}
