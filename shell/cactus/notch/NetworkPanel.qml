import QtQuick
import Quickshell.Networking
import qs.theme
import qs.common
import qs.panel

// Wi-Fi desde el notch: prenderlo y apagarlo y las redes cercanas. Una
// guardada o abierta se conecta con un clic; una con contraseña se abre
// en Ajustes → Red para escribirla.
Item {
    id: root

    readonly property var devices: Networking.devices.values
    readonly property var wifi: root.devices.find(d => d.type === DeviceType.Wifi) ?? null
    readonly property var wired: root.devices.find(d => d.type === DeviceType.Wired && d.connected) ?? null
    readonly property var networks: {
        if (!root.wifi || !Networking.wifiEnabled)
            return [];
        return root.wifi.networks.values.slice().sort((a, b) => (b.connected - a.connected) || (b.known - a.known) || (b.signalStrength - a.signalStrength)).slice(0, 6);
    }

    implicitWidth: 300
    implicitHeight: column.implicitHeight

    function secured(n) {
        return n.security !== WifiSecurityType.Open && n.security !== WifiSecurityType.Unknown;
    }

    function settings() {
        NotchState.close();
        PanelState.show("network");
    }

    Column {
        id: column
        width: parent.width
        spacing: 4

        NotchHeader {
            text: "Wi-Fi"
            hasSwitch: !!root.wifi
            checked: Networking.wifiEnabled
            onToggled: on => Networking.wifiEnabled = on
        }

        NotchRow {
            visible: !!root.wired
            icon: "lan"
            label: I18n.tr("Cable")
            detail: I18n.tr("Conectado")
            highlighted: true
        }

        Repeater {
            model: root.networks

            delegate: NotchRow {
                required property var modelData
                icon: ["signal_wifi_0_bar", "network_wifi_1_bar", "network_wifi_2_bar", "network_wifi_3_bar", "signal_wifi_4_bar"][Math.max(1, Math.ceil(modelData.signalStrength * 4))]
                label: modelData.name
                detail: modelData.connected ? I18n.tr("Conectada") : (modelData.known ? I18n.tr("Guardada") : (root.secured(modelData) ? I18n.tr("Protegida") : I18n.tr("Abierta")))
                highlighted: modelData.connected
                onClicked: {
                    if (modelData.connected)
                        return;
                    if (!modelData.known && root.secured(modelData))
                        root.settings();
                    else
                        modelData.connect();
                }
            }
        }

        Text {
            visible: !!root.wifi && Networking.wifiEnabled && root.networks.length === 0
            width: parent.width
            topPadding: 8
            bottomPadding: 8
            horizontalAlignment: Text.AlignHCenter
            text: I18n.tr("Buscando redes…")
            color: Theme.notchFgDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 18 : 13
        }

        Item {
            width: 1
            height: 6
        }

        NotchButton {
            text: I18n.tr("Configuración de red")
            onClicked: root.settings()
        }
    }
}
