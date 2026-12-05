import QtQuick
import Quickshell.Bluetooth
import qs.theme
import qs.panel

// Bluetooth: apagado, prendido o lo que está conectado. Clic: Ajustes →
// Bluetooth. Sin placa de Bluetooth no se muestra.
BarModule {
    id: root

    readonly property var adapter: Bluetooth.defaultAdapter
    readonly property var connected: (root.adapter?.devices.values ?? []).filter(d => d.connected)

    shown: !!root.adapter
    implicitWidth: reading.implicitWidth
    implicitHeight: reading.implicitHeight

    BarReading {
        id: reading
        icon: !root.adapter?.enabled ? "bluetooth_disabled" : (root.connected.length > 0 ? "bluetooth_connected" : "bluetooth")
        label: {
            if (!BarCatalog.option("bluetooth", "name") || root.connected.length === 0)
                return "";
            const d = root.connected[0];
            const name = d.name || d.deviceName || "";
            return root.connected.length > 1 ? name + " +" + (root.connected.length - 1) : name;
        }
        maxWidth: 140
        tint: root.adapter?.enabled ? Theme.c.text : Theme.c.textDim
        onClicked: PanelState.show("bluetooth")
    }
}
