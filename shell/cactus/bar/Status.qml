import QtQuick
import Quickshell
import Quickshell.Services.Pipewire
import Quickshell.Services.UPower
import Quickshell.Networking
import qs.theme
import qs.config
import qs.common
import qs.notifications
import qs.panel

// Red y batería (clic: panel de control), volumen (rueda para cambiarlo,
// clic para silenciar), notificaciones y el botón de Tuna. Cada uno con su
// ícono y el dato al lado.
Row {
    id: root

    spacing: 12

    readonly property var sink: Pipewire.defaultAudioSink
    readonly property var battery: UPower.displayDevice
    readonly property var devices: Networking.devices.values
    readonly property var wired: root.devices.find(d => d.type === DeviceType.Wired && d.connected) ?? null
    readonly property var wifi: root.devices.find(d => d.type === DeviceType.Wifi) ?? null
    readonly property var wifiNet: root.wifi?.networks.values.find(n => n.connected) ?? null
    readonly property string network: {
        if (root.wired)
            return "Cable";
        if (root.wifiNet)
            return root.wifiNet.name;
        return root.wifi && !Networking.wifiEnabled ? "Wi-Fi apagado" : "Sin red";
    }
    readonly property string networkIcon: {
        if (root.wired)
            return "lan";
        if (root.wifiNet)
            return ["signal_wifi_0_bar", "network_wifi_1_bar", "network_wifi_2_bar", "network_wifi_3_bar", "signal_wifi_4_bar"][Math.max(1, Math.ceil(root.wifiNet.signalStrength * 4))];
        return root.wifi && !Networking.wifiEnabled ? "wifi_off" : "signal_wifi_off";
    }
    readonly property bool charging: root.battery?.state === UPowerDeviceState.Charging
    readonly property real level: root.battery?.percentage ?? 1

    PwObjectTracker {
        objects: [root.sink]
    }

    // Un ícono con su dato al lado.
    component Reading: Item {
        id: reading

        property string icon
        property string label
        property color tint: Theme.c.text
        property int maxWidth: 140
        signal clicked
        signal wheel(var event)

        anchors.verticalCenter: parent ? parent.verticalCenter : undefined
        implicitWidth: line.implicitWidth
        implicitHeight: line.implicitHeight

        Row {
            id: line
            anchors.verticalCenter: parent.verticalCenter
            spacing: 6

            Icon {
                anchors.verticalCenter: parent.verticalCenter
                name: reading.icon
                size: Theme.pixel ? 20 : 18
                color: reading.tint
            }

            Text {
                visible: reading.label !== ""
                anchors.verticalCenter: parent.verticalCenter
                text: reading.label
                color: reading.tint
                font.family: Theme.fontBody
                font.pixelSize: Theme.fontSize
                width: Math.min(implicitWidth, reading.maxWidth)
                elide: Text.ElideRight
            }
        }

        MouseArea {
            anchors.fill: parent
            anchors.margins: -8
            cursorShape: Qt.PointingHandCursor
            onClicked: reading.clicked()
            onWheel: event => reading.wheel(event)
        }
    }

    Pill {
        Reading {
            icon: root.networkIcon
            label: root.network
            tint: root.network === "Sin red" ? Theme.c.accent2 : Theme.c.text
            onClicked: PanelState.show("network")
        }

        Reading {
            readonly property var audio: root.sink?.audio ?? null
            icon: {
                if (!audio)
                    return "volume_off";
                if (audio.muted || audio.volume === 0)
                    return "volume_off";
                return audio.volume < 0.34 ? "volume_mute" : (audio.volume < 0.67 ? "volume_down" : "volume_up");
            }
            label: !audio ? "Sin audio" : (audio.muted ? "Silencio" : Math.round(audio.volume * 100) + "%")
            tint: audio?.muted ? Theme.c.textDim : Theme.c.text
            onClicked: if (audio)
                audio.muted = !audio.muted
            onWheel: event => {
                if (!audio)
                    return;
                const step = event.angleDelta.y > 0 ? 0.05 : -0.05;
                audio.volume = Math.max(0, Math.min(1, audio.volume + step));
            }
        }

        Reading {
            visible: root.battery?.isLaptopBattery ?? false
            icon: {
                if (root.charging)
                    return "battery_charging_full";
                if (root.level >= 0.95)
                    return "battery_full";
                const bars = ["battery_0_bar", "battery_1_bar", "battery_2_bar", "battery_3_bar", "battery_4_bar", "battery_5_bar", "battery_6_bar"];
                return bars[Math.max(0, Math.min(6, Math.floor(root.level * 7)))];
            }
            label: Math.round(root.level * 100) + "%"
            tint: root.level < 0.15 && !root.charging ? Theme.c.accent2 : Theme.c.text
            onClicked: PanelState.show("power")
        }
    }

    // Campanita: cantidad de notificaciones; abre el centro.
    Pill {
        padding: 14

        Reading {
            readonly property int count: Notifs.all.length
            icon: Notifs.dnd ? "notifications_off" : (count > 0 ? "notifications_active" : "notifications")
            label: Notifs.dnd || count === 0 ? "" : String(count)
            tint: count > 0 && !Notifs.dnd ? Theme.c.accent : Theme.c.textDim
            onClicked: Notifs.centerOpen = !Notifs.centerOpen
        }
    }

    // Botón de Tuna: abre la ventana para escribirle.
    Rectangle {
        id: tuna

        anchors.verticalCenter: parent.verticalCenter
        width: 44
        height: 44
        radius: Theme.radius(tunaArea.containsMouse ? 14 : 22)
        color: Theme.c.accent
        border.width: Theme.border
        border.color: Theme.c.outline

        // Material: al pasar el mouse, el círculo se vuelve un cuadrado redondeado.
        Behavior on radius {
            NumberAnimation {
                duration: Theme.animMs
                easing.type: Easing.OutBack
            }
        }

        Icon {
            anchors.centerIn: parent
            name: "auto_awesome"
            size: 24
            filled: true
            color: Theme.c.onAccent
        }

        MouseArea {
            id: tunaArea
            anchors.fill: parent
            hoverEnabled: true
            cursorShape: Qt.PointingHandCursor
            onClicked: Quickshell.execDetached(Config.tuna)
        }
    }
}
