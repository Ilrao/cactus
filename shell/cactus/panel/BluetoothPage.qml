import QtQuick
import Quickshell.Bluetooth
import qs.theme
import qs.common

// Bluetooth con BlueZ: prender, buscar, vincular y conectar.
Page {
    id: root

    readonly property var adapter: Bluetooth.defaultAdapter
    readonly property bool on: adapter?.enabled ?? false
    readonly property var all: adapter ? adapter.devices.values : []
    readonly property var mine: all.filter(d => d.paired || d.bonded)
    readonly property var nearby: all.filter(d => !d.paired && !d.bonded && d.deviceName !== "")

    title: "Bluetooth"
    subtitle: !adapter ? "No se encontró Bluetooth" : (on ? (adapter.discovering ? "Buscando dispositivos…" : "Prendido") : "Apagado")

    header: Switch {
        visible: !!root.adapter
        checked: root.on
        onToggled: on => root.adapter.enabled = on
    }

    // Al cerrar el panel deja de buscar.
    Component.onDestruction: if (adapter && adapter.discovering)
        adapter.discovering = false

    function deviceIcon(d) {
        const icon = d.icon ?? "";
        if (icon.includes("headset") || icon.includes("headphone") || icon.includes("audio"))
            return "headphones";
        if (icon.includes("keyboard"))
            return "keyboard";
        if (icon.includes("mouse"))
            return "mouse";
        if (icon.includes("phone"))
            return "smartphone";
        if (icon.includes("gaming") || icon.includes("joystick"))
            return "sports_esports";
        return "bluetooth";
    }

    function detail(d) {
        if (d.pairing)
            return "Vinculando…";
        if (d.state === BluetoothDeviceState.Connecting)
            return "Conectando…";
        if (d.state === BluetoothDeviceState.Disconnecting)
            return "Desconectando…";
        const parts = [d.connected ? "Conectado" : "No conectado"];
        if (d.batteryAvailable)
            parts.push("batería " + Math.round(d.battery * 100) + " %");
        return parts.join(", ");
    }

    Text {
        visible: !root.adapter
        width: parent.width
        text: "Si la compu tiene Bluetooth, revisá que el servicio esté prendido: cactus setup lo activa."
        color: Theme.c.textDim
        font.family: Theme.fontBody
        font.pixelSize: Theme.pixel ? 22 : 15
        wrapMode: Text.Wrap
    }

    Card {
        visible: root.on
        width: parent.width
        title: "Mis dispositivos"
        icon: "devices"

        Repeater {
            model: root.mine

            ItemRow {
                id: dev

                required property var modelData
                width: parent.width
                icon: root.deviceIcon(modelData)
                title: modelData.name || modelData.deviceName
                detail: root.detail(modelData)
                highlighted: modelData.connected

                Button {
                    text: "Olvidar"
                    onClicked: dev.modelData.forget()
                }

                Button {
                    text: dev.modelData.connected ? "Desconectar" : "Conectar"
                    filled: !dev.modelData.connected
                    onClicked: {
                        if (dev.modelData.connected)
                            dev.modelData.disconnect();
                        else
                            dev.modelData.connect();
                    }
                }
            }
        }

        Text {
            visible: root.mine.length === 0
            text: "Todavía no vinculaste nada."
            color: Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 22 : 15
        }
    }

    Card {
        visible: root.on
        width: parent.width
        title: "Cerca"
        icon: "bluetooth_searching"
        subtitle: root.adapter?.discovering ? "Poné el dispositivo en modo de vinculación" : ""

        Button {
            text: root.adapter?.discovering ? "Dejar de buscar" : "Buscar dispositivos"
            icon: "search"
            filled: !(root.adapter?.discovering ?? false)
            onClicked: root.adapter.discovering = !root.adapter.discovering
        }

        Repeater {
            model: root.nearby

            ItemRow {
                id: near

                required property var modelData
                width: parent.width
                icon: root.deviceIcon(modelData)
                title: modelData.deviceName
                detail: modelData.pairing ? "Vinculando…" : modelData.address

                // Al terminar de vincular: confiar y conectar.
                Connections {
                    target: near.modelData

                    function onPairedChanged() {
                        if (near.modelData.paired) {
                            near.modelData.trusted = true;
                            near.modelData.connect();
                        }
                    }
                }

                Button {
                    text: near.modelData.pairing ? "Cancelar" : "Vincular"
                    filled: !near.modelData.pairing
                    onClicked: {
                        if (near.modelData.pairing)
                            near.modelData.cancelPair();
                        else
                            near.modelData.pair();
                    }
                }
            }
        }
    }
}
