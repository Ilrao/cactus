import QtQuick
import Quickshell.Services.UPower
import qs.theme
import qs.panel

// Batería (solo si la compu tiene). Clic: Ajustes → Energía.
BarModule {
    id: root

    readonly property var battery: UPower.displayDevice
    readonly property bool charging: root.battery?.state === UPowerDeviceState.Charging
    readonly property real level: root.battery?.percentage ?? 1

    shown: root.battery?.isLaptopBattery ?? false
    implicitWidth: reading.implicitWidth
    implicitHeight: reading.implicitHeight

    BarReading {
        id: reading
        icon: {
            if (root.charging)
                return "battery_charging_full";
            if (root.level >= 0.95)
                return "battery_full";
            const bars = ["battery_0_bar", "battery_1_bar", "battery_2_bar", "battery_3_bar", "battery_4_bar", "battery_5_bar", "battery_6_bar"];
            return bars[Math.max(0, Math.min(6, Math.floor(root.level * 7)))];
        }
        label: BarCatalog.option("battery", "percent") ? Math.round(root.level * 100) + "%" : ""
        tint: root.level < 0.15 && !root.charging ? Theme.c.accent2 : Theme.c.text
        onClicked: PanelState.show("power")
    }
}
