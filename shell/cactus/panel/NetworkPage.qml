import QtQuick
import Quickshell.Networking
import qs.theme
import qs.common

// Wi-Fi y cable, con NetworkManager.
Page {
    id: root

    title: I18n.tr("Red")
    subtitle: {
        switch (Networking.connectivity) {
        case NetworkConnectivity.Full:
            return I18n.tr("Conectado a Internet");
        case NetworkConnectivity.Portal:
            return I18n.tr("La red pide iniciar sesión en el navegador");
        case NetworkConnectivity.Limited:
            return I18n.tr("Conectado, pero sin Internet");
        case NetworkConnectivity.None:
            return I18n.tr("Sin conexión");
        default:
            return "";
        }
    }

    header: Row {
        spacing: 14
        visible: !!root.wifi

        Text {
            anchors.verticalCenter: parent.verticalCenter
            text: "Wi-Fi"
            color: Theme.c.text
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 22 : 15
        }

        Switch {
            checked: Networking.wifiEnabled
            onToggled: on => Networking.wifiEnabled = on
        }
    }

    readonly property var devices: Networking.devices.values
    readonly property var wifi: devices.find(d => d.type === DeviceType.Wifi) ?? null
    readonly property var wired: devices.filter(d => d.type === DeviceType.Wired)

    // Las redes conectadas primero, después las guardadas y después por señal.
    readonly property var networks: {
        if (!wifi || !Networking.wifiEnabled)
            return [];
        return wifi.networks.values.slice().sort((a, b) => (b.connected - a.connected) || (b.known - a.known) || (b.signalStrength - a.signalStrength));
    }

    // Red que está pidiendo la contraseña.
    property string asking: ""
    property string failed: ""

    // Buscar redes solo mientras la página está abierta.
    Binding {
        target: root.wifi
        property: "scannerEnabled"
        value: true
        when: !!root.wifi && Networking.wifiEnabled
    }

    Component.onDestruction: if (wifi)
        wifi.scannerEnabled = false

    function secured(n) {
        return n.security !== WifiSecurityType.Open && n.security !== WifiSecurityType.Unknown;
    }

    function bars(n) {
        return Math.max(1, Math.ceil(n.signalStrength * 4));
    }

    function stateText(n) {
        if (n.state === ConnectionState.Connecting)
            return I18n.tr("Conectando…");
        if (n.state === ConnectionState.Disconnecting)
            return I18n.tr("Desconectando…");
        if (n.connected)
            return I18n.tr("Conectada");
        if (root.failed === n.name)
            return I18n.tr("No se pudo conectar");
        return n.known ? I18n.tr("Guardada") : (root.secured(n) ? I18n.tr("Con contraseña") : I18n.tr("Abierta"));
    }

    Text {
        visible: Networking.backend === NetworkBackendType.None
        width: parent.width
        text: I18n.tr("Para manejar la red desde acá hace falta NetworkManager.")
        color: Theme.c.textDim
        font.family: Theme.fontBody
        font.pixelSize: Theme.pixel ? 22 : 15
        wrapMode: Text.Wrap
    }

    Card {
        visible: root.wired.length > 0
        width: parent.width
        title: I18n.tr("Cable")
        icon: "lan"

        Repeater {
            model: root.wired

            ItemRow {
                required property var modelData
                width: parent.width
                icon: "lan"
                title: modelData.name
                detail: modelData.connected ? I18n.tr("Conectado") : I18n.tr("Desconectado")
                highlighted: modelData.connected
            }
        }
    }

    Card {
        visible: !!root.wifi
        width: parent.width
        title: "Wi-Fi"
        icon: "wifi"
        subtitle: !Networking.wifiEnabled ? I18n.tr("Apagado") : (root.networks.length === 0 ? I18n.tr("Buscando redes…") : I18n.n(root.networks.length, "%1 red", "%1 redes"))

        Repeater {
            model: root.networks

            Column {
                id: net

                required property var modelData
                width: parent.width
                spacing: 8

                Connections {
                    target: net.modelData

                    function onConnectionFailed(reason) {
                        if (reason === ConnectionFailReason.NoSecrets && root.secured(net.modelData)) {
                            root.asking = net.modelData.name;
                        } else {
                            root.failed = net.modelData.name;
                        }
                    }

                    function onConnectedChanged() {
                        if (net.modelData.connected && root.asking === net.modelData.name)
                            root.asking = "";
                    }
                }

                ItemRow {
                    width: parent.width
                    icon: ["signal_wifi_0_bar", "network_wifi_1_bar", "network_wifi_2_bar", "network_wifi_3_bar", "signal_wifi_4_bar"][root.bars(net.modelData)]
                    title: net.modelData.name
                    detail: root.stateText(net.modelData)
                    highlighted: net.modelData.connected

                    Button {
                        visible: net.modelData.known && !net.modelData.connected
                        text: I18n.tr("Olvidar")
                        onClicked: net.modelData.forget()
                    }

                    Button {
                        text: net.modelData.connected ? I18n.tr("Desconectar") : I18n.tr("Conectar")
                        filled: !net.modelData.connected
                        enabled: !net.modelData.stateChanging
                        onClicked: {
                            root.failed = "";
                            if (net.modelData.connected)
                                net.modelData.disconnect();
                            else if (!net.modelData.known && root.secured(net.modelData))
                                root.asking = net.modelData.name;
                            else
                                net.modelData.connect();
                        }
                    }
                }

                // Contraseña de la red.
                Row {
                    visible: root.asking === net.modelData.name
                    width: parent.width
                    spacing: 10

                    Rectangle {
                        width: parent.width - join.width - 10
                        height: 44
                        radius: Theme.radius(22)
                        color: Theme.hard ? Theme.c.surface : Theme.c.surfaceHighest
                        border.width: Theme.border
                        border.color: Theme.c.outline

                        TextInput {
                            id: psk
                            anchors.fill: parent
                            anchors.leftMargin: 18
                            anchors.rightMargin: 18
                            verticalAlignment: TextInput.AlignVCenter
                            echoMode: TextInput.Password
                            color: Theme.c.text
                            font.family: Theme.fontBody
                            font.pixelSize: Theme.pixel ? 22 : 15
                            focus: visible
                            onAccepted: join.clicked()
                        }

                        Text {
                            visible: psk.text === ""
                            anchors.verticalCenter: parent.verticalCenter
                            x: 18
                            text: I18n.tr("Contraseña de %1").arg(net.modelData.name)
                            color: Theme.c.textDim
                            font.family: Theme.fontBody
                            font.pixelSize: Theme.pixel ? 22 : 15
                        }
                    }

                    Button {
                        id: join
                        text: I18n.tr("Conectar")
                        filled: true
                        enabled: psk.text.length >= 8
                        onClicked: {
                            if (psk.text.length < 8)
                                return;
                            net.modelData.connectWithPsk(psk.text);
                            psk.text = "";
                        }
                    }
                }
            }
        }
    }
}
