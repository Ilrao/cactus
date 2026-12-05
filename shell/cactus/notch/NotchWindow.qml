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
// sistema. Con la barra abajo (o sin notch), una tarjeta pegada a la barra
// sobre el módulo tocado. Un clic afuera o Esc lo cierra.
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

    // Con la barra arriba y notch, el panel sale del notch. Si no (barra
    // abajo o sin notch), es una tarjeta pegada a la barra, sobre el módulo
    // que se tocó.
    readonly property bool attached: BarCatalog.notch
    readonly property bool atBottom: BarCatalog.position === "bottom"

    Reveal {
        id: reveal
        open: win.open
        distance: !win.attached && win.atBottom ? 12 : -12
    }

    MouseArea {
        anchors.fill: parent
        onClicked: NotchState.close()
    }

    Item {
        id: frame

        readonly property real flare: win.attached ? notch.flare : 0
        readonly property real headHeight: win.attached ? BarCatalog.height : 0
        readonly property real contentWidth: Math.max(win.attached ? head.implicitWidth - notch.flare * 2 : 0, loader.item ? loader.item.implicitWidth + 32 : 0)
        // Centrado donde está el notch de la barra o el módulo tocado (o en
        // el medio), sin salirse de la pantalla.
        readonly property real centerX: {
            if (win.attached)
                return NotchState.centers[win.modelData?.name ?? ""] ?? parent.width / 2;
            return NotchState.anchorX >= 0 ? NotchState.anchorX : parent.width / 2;
        }

        focus: win.open
        Keys.onEscapePressed: NotchState.close()

        x: Math.round(Math.max(win.attached ? 0 : 8, Math.min(parent.width - width - (win.attached ? 0 : 8), centerX - width / 2)))
        y: win.attached ? 0 : (win.atBottom ? parent.height - BarCatalog.height - 8 - height : BarCatalog.height + 8)
        width: contentWidth + flare * 2
        height: headHeight + (loader.item ? loader.item.implicitHeight + (win.attached ? 18 : 32) : 0)
        opacity: reveal.opacity
        transform: Translate {
            y: win.attached ? Math.min(0, reveal.shift) : reveal.shift
        }

        NotchShape {
            id: notch
            visible: win.attached
            anchors.fill: parent
        }

        Rectangle {
            visible: !win.attached
            anchors.fill: parent
            radius: Theme.radius(24)
            color: Theme.notch
            border.width: Theme.border
            border.color: Theme.c.outline
        }

        // Que un clic adentro no lo cierre.
        MouseArea {
            x: frame.flare
            width: parent.width - frame.flare * 2
            height: parent.height
        }

        // Lo mismo que el notch de la barra, en el mismo lugar.
        NotchBar {
            id: head
            visible: win.attached
            anchors.horizontalCenter: parent.horizontalCenter
            width: implicitWidth
            height: frame.headHeight
            barWindow: win
            screen: win.modelData
            zones: BarCatalog.mode === "island" ? ["left", "center", "right"] : ["center"]
            hoverEnabled: false
        }

        Loader {
            id: loader
            x: frame.flare + 16
            y: win.attached ? frame.headHeight : 16
            width: frame.contentWidth - 32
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
