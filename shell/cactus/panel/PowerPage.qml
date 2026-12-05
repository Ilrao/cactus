import QtQuick
import Quickshell.Services.UPower
import qs.theme
import qs.config
import qs.common

// Perfil de energía (power-profiles-daemon), batería y bloqueo automático.
Page {
    id: root

    readonly property var battery: UPower.displayDevice
    readonly property bool hasBattery: battery?.isLaptopBattery ?? false

    title: "Energía"
    subtitle: hasBattery ? (UPower.onBattery ? "Usando la batería" : "Enchufada") : "Enchufada"

    function duration(seconds) {
        if (!seconds || seconds <= 0)
            return "";
        const h = Math.floor(seconds / 3600);
        const m = Math.round((seconds % 3600) / 60);
        return h > 0 ? h + " h " + m + " min" : m + " min";
    }

    Card {
        width: parent.width
        title: "Perfil"
        icon: "speed"
        subtitle: PowerProfiles.degradationReason === PerformanceDegradationReason.HighTemperature ? "Rendimiento reducido por temperatura" : (PowerProfiles.degradationReason === PerformanceDegradationReason.LapDetected ? "Rendimiento reducido: la compu está sobre las piernas" : "")

        Segmented {
            options: [
                {
                    id: PowerProfile.PowerSaver,
                    label: "Ahorro"
                },
                {
                    id: PowerProfile.Balanced,
                    label: "Equilibrado"
                }
            ].concat(PowerProfiles.hasPerformanceProfile ? [
                    {
                        id: PowerProfile.Performance,
                        label: "Rendimiento"
                    }
                ] : [])
            current: PowerProfiles.profile
            onPicked: id => PowerProfiles.profile = id
        }

        Text {
            width: parent.width
            text: "Ahorro baja el consumo y el ruido; Rendimiento deja que el procesador vaya al máximo."
            color: Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 20 : 13
            wrapMode: Text.Wrap
        }
    }

    Card {
        visible: root.hasBattery
        width: parent.width
        title: "Batería"
        icon: "battery_full"
        subtitle: root.hasBattery ? Math.round(root.battery.percentage * 100) + " %" : ""

        Slider {
            width: parent.width
            value: root.battery?.percentage ?? 0
            enabled: false
            opacity: 1
        }

        Text {
            width: parent.width
            text: {
                const b = root.battery;
                if (!b)
                    return "";
                if (b.state === UPowerDeviceState.Charging) {
                    const t = root.duration(b.timeToFull);
                    return t ? "Cargando: llena en " + t : "Cargando";
                }
                if (b.state === UPowerDeviceState.FullyCharged)
                    return "Cargada";
                const t = root.duration(b.timeToEmpty);
                return t ? "Quedan " + t : "";
            }
            color: Theme.c.text
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 22 : 15
        }

        Text {
            visible: root.battery?.healthSupported ?? false
            text: "Salud: " + Math.round(root.battery?.healthPercentage ?? 0) + " % de la capacidad original"
            color: Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 20 : 13
        }
    }

    Card {
        width: parent.width
        title: "Bloqueo automático"
        icon: "lock_clock"
        subtitle: "Sin usar la compu durante"

        Segmented {
            options: [
                {
                    id: 0,
                    label: "Nunca"
                },
                {
                    id: 5,
                    label: "5 min"
                },
                {
                    id: 10,
                    label: "10 min"
                },
                {
                    id: 15,
                    label: "15 min"
                },
                {
                    id: 30,
                    label: "30 min"
                }
            ]
            current: Config.lockAfterMinutes
            onPicked: id => Config.setLockAfterMinutes(id)
        }
    }
}
