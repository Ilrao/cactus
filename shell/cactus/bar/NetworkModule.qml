import QtQuick
import Quickshell.Networking
import qs.theme
import qs.common

// Red: cable o Wi-Fi (con la señal); clic para ver las redes. Ícono y
// nombre, solo ícono o solo texto.
BarModule {
    id: root

    readonly property var devices: Networking.devices.values
    readonly property var wired: root.devices.find(d => d.type === DeviceType.Wired && d.connected) ?? null
    readonly property var wifi: root.devices.find(d => d.type === DeviceType.Wifi) ?? null
    readonly property var wifiNet: root.wifi?.networks.values.find(n => n.connected) ?? null
    readonly property string name: {
        if (root.wired)
            return I18n.tr("Cable");
        if (root.wifiNet)
            return root.wifiNet.name;
        return root.wifi && !Networking.wifiEnabled ? I18n.tr("Wi-Fi apagado") : I18n.tr("Sin red");
    }

    implicitWidth: reading.implicitWidth
    implicitHeight: reading.implicitHeight

    BarReading {
        id: reading
        icon: {
            if (root.wired)
                return "lan";
            if (root.wifiNet)
                return ["signal_wifi_0_bar", "network_wifi_1_bar", "network_wifi_2_bar", "network_wifi_3_bar", "signal_wifi_4_bar"][Math.max(1, Math.ceil(root.wifiNet.signalStrength * 4))];
            return root.wifi && !Networking.wifiEnabled ? "wifi_off" : "signal_wifi_off";
        }
        withGlyph: (root.styleOverride || BarCatalog.moduleStyle("network")) !== "text"
        label: (root.styleOverride || BarCatalog.moduleStyle("network")) !== "icon" ? root.name : ""
        maxWidth: 140
        tint: root.name === I18n.tr("Sin red") ? Theme.c.accent2 : root.fg
        onClicked: root.openPanel("network")
    }
}
