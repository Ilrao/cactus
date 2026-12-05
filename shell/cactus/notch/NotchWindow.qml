import QtQuick
import Quickshell
import Quickshell.Wayland
import qs.theme
import qs.common
import qs.bar
import qs.notifications

// El panel que se despliega desde el notch: arriba lo mismo que el notch de
// la barra (que queda tapado) y abajo el panel elegido en NotchState:
// notificaciones, calendario, reproductor, Wi-Fi, Bluetooth, sonido o
// sistema. Un clic afuera o Esc lo cierra.
PanelWindow {
    id: win

    required property var modelData
    screen: modelData

    readonly property bool here: (NotchState.screen === null ? Quickshell.screens[0]?.name : NotchState.screen?.name) === modelData?.name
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

    NotchShape {
        id: notch

        readonly property real contentWidth: Math.max(head.implicitWidth - flare * 2, loader.item ? loader.item.implicitWidth + 32 : 0)
        readonly property real headHeight: BarCatalog.height

        focus: win.open
        Keys.onEscapePressed: NotchState.close()

        // Centrado donde está el notch de la barra (o en el medio), sin
        // salirse de la pantalla.
        readonly property real centerX: NotchState.centers[win.modelData?.name ?? ""] ?? parent.width / 2
        x: Math.round(Math.max(0, Math.min(parent.width - width, centerX - width / 2)))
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

        // Lo mismo que el notch de la barra, en el mismo lugar.
        NotchBar {
            id: head
            anchors.horizontalCenter: parent.horizontalCenter
            width: implicitWidth
            height: notch.headHeight
            barWindow: win
            screen: win.modelData
            zones: BarCatalog.mode === "island" ? ["left", "center", "right"] : ["center"]
            hoverEnabled: false
        }

        Loader {
            id: loader
            x: notch.flare + 16
            y: notch.headHeight
            width: notch.contentWidth - 32
            sourceComponent: ({
                    notifications: notificationsPanel,
                    calendar: calendarPanel,
                    media: mediaPanel,
                    network: networkPanel,
                    bluetooth: bluetoothPanel,
                    volume: volumePanel,
                    system: systemPanel
                })[win.shown] ?? null
        }
    }

    Component {
        id: notificationsPanel
        NotificationsPanel {}
    }
    Component {
        id: calendarPanel
        CalendarPanel {}
    }
    Component {
        id: mediaPanel
        MediaPanel {}
    }
    Component {
        id: networkPanel
        NetworkPanel {}
    }
    Component {
        id: bluetoothPanel
        BluetoothPanel {}
    }
    Component {
        id: volumePanel
        VolumePanel {}
    }
    Component {
        id: systemPanel
        SystemPanel {}
    }
}
