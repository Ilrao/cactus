import QtQuick
import Quickshell
import Quickshell.Wayland
import qs.theme
import qs.common
import qs.bar
import qs.notifications

// El panel que se despliega desde el notch: arriba la fecha y la hora (en
// el mismo lugar que el notch de la barra, que queda tapado) y abajo el
// panel elegido en NotchState. Un clic afuera o Esc lo cierra.
PanelWindow {
    id: win

    required property var modelData
    screen: modelData

    readonly property bool here: !modelData || (NotchState.screen === null ? modelData === Quickshell.screens[0] : NotchState.screen === modelData)
    readonly property bool open: NotchState.panel !== "" && here
    // El último panel abierto: se sigue viendo mientras se cierra.
    property string shown: ""
    onOpenChanged: if (open)
        shown = NotchState.panel
    Connections {
        target: NotchState
        function onPanelChanged() {
            if (NotchState.panel !== "")
                win.shown = NotchState.panel;
        }
    }

    visible: reveal.active
    anchors {
        top: true
        bottom: true
        left: true
        right: true
    }
    exclusionMode: ExclusionMode.Ignore
    focusable: true
    color: "transparent"
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.keyboardFocus: win.open ? WlrKeyboardFocus.OnDemand : WlrKeyboardFocus.None
    WlrLayershell.namespace: "cactus-notch"

    Reveal {
        id: reveal
        open: win.open
        distance: -12
    }

    MouseArea {
        anchors.fill: parent
        onClicked: NotchState.close()
    }

    SystemClock {
        id: clock
        precision: SystemClock.Minutes
    }

    NotchShape {
        id: notch

        readonly property real contentWidth: Math.max(head.implicitWidth + 44, loader.item ? loader.item.implicitWidth + 32 : 0)
        readonly property real headHeight: BarCatalog.height

        focus: win.open
        Keys.onEscapePressed: NotchState.close()

        anchors.horizontalCenter: parent.horizontalCenter
        width: contentWidth + flare * 2
        height: headHeight + (loader.item ? loader.item.implicitHeight + 18 : 0)
        opacity: reveal.opacity
        transform: Translate {
            y: Math.min(0, reveal.shift)
        }

        // Que un clic adentro no lo cierre.
        MouseArea {
            x: notch.flare
            width: parent.width - notch.flare * 2
            height: parent.height
        }

        Row {
            id: head
            anchors.horizontalCenter: parent.horizontalCenter
            height: notch.headHeight
            spacing: 14

            Text {
                anchors.verticalCenter: parent.verticalCenter
                text: clock.date.toLocaleDateString(Qt.locale(), "ddd d MMM")
                color: Theme.notchFgDim
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 18 : 13
            }

            Text {
                anchors.verticalCenter: parent.verticalCenter
                text: Qt.formatDateTime(clock.date, "HH:mm")
                color: Theme.notchFg
                font.family: Theme.fontDisplay
                font.pixelSize: Theme.pixel ? 14 : 17
                font.weight: Font.Bold
            }
        }

        Loader {
            id: loader
            x: notch.flare + 16
            y: notch.headHeight
            width: notch.contentWidth - 32
            sourceComponent: ({
                    notifications: notificationsPanel
                })[win.shown] ?? null
        }
    }

    Component {
        id: notificationsPanel
        NotificationsPanel {}
    }
}
