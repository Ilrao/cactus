import QtQuick
import Quickshell.Bluetooth
import qs.theme
import qs.common
import qs.panel

// Bluetooth desde el notch: prenderlo y apagarlo y los dispositivos
// vinculados (clic para conectar o desconectar). Vincular uno nuevo, en
// Ajustes → Bluetooth.
Item {
    id: root

    readonly property var adapter: Bluetooth.defaultAdapter
    readonly property var mine: (root.adapter?.devices.values ?? []).filter(d => d.paired || d.bonded)

    implicitWidth: 300
    implicitHeight: column.implicitHeight

    function icon(d) {
        const i = d.icon ?? "";
        if (i.includes("headset") || i.includes("headphone") || i.includes("audio"))
            return "headphones";
        if (i.includes("keyboard"))
            return "keyboard";
        if (i.includes("mouse"))
            return "mouse";
        if (i.includes("phone"))
            return "smartphone";
        if (i.includes("gaming") || i.includes("joystick"))
            return "sports_esports";
        return "bluetooth";
    }

    Column {
        id: column
        width: parent.width
        spacing: 4

        NotchHeader {
            text: "Bluetooth"
            hasSwitch: !!root.adapter
            checked: root.adapter?.enabled ?? false
            onToggled: on => root.adapter.enabled = on
        }

        Text {
            visible: !root.adapter || (root.adapter.enabled && root.mine.length === 0)
            width: parent.width
            topPadding: 8
            bottomPadding: 8
            horizontalAlignment: Text.AlignHCenter
            wrapMode: Text.Wrap
            text: !root.adapter ? "No hay Bluetooth en esta compu." : "Todavía no vinculaste nada."
            color: Theme.notchFgDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 18 : 13
        }

        Repeater {
            model: root.adapter?.enabled ? root.mine : []

            delegate: NotchRow {
                required property var modelData
                icon: root.icon(modelData)
                label: modelData.name || modelData.deviceName
                detail: modelData.connected ? (modelData.batteryAvailable ? "Conectado · " + Math.round(modelData.battery * 100) + "%" : "Conectado") : "Vinculado"
                highlighted: modelData.connected
                onClicked: modelData.connected ? modelData.disconnect() : modelData.connect()
            }
        }

        Item {
            width: 1
            height: 6
        }

        NotchButton {
            text: "Configuración de Bluetooth"
            onClicked: {
                NotchState.close();
                PanelState.show("bluetooth");
            }
        }
    }
}
