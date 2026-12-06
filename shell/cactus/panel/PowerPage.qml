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

    title: I18n.tr("Energía")
    subtitle: hasBattery ? (UPower.onBattery ? I18n.tr("Usando la batería") : I18n.tr("Enchufada")) : I18n.tr("Enchufada")

    function duration(seconds) {
        if (!seconds || seconds <= 0)
            return "";
        const h = Math.floor(seconds / 3600);
        const m = Math.round((seconds % 3600) / 60);
        return h > 0 ? I18n.tr("%1 h %2 min").arg(h).arg(m) : I18n.tr("%1 min").arg(m);
    }

    Card {
        width: parent.width
        title: I18n.tr("Perfil")
        icon: "speed"
        subtitle: PowerProfiles.degradationReason === PerformanceDegradationReason.HighTemperature ? I18n.tr("Rendimiento reducido por temperatura") : (PowerProfiles.degradationReason === PerformanceDegradationReason.LapDetected ? I18n.tr("Rendimiento reducido: la compu está sobre las piernas") : "")

        Segmented {
            options: [
                {
                    id: PowerProfile.PowerSaver,
                    label: I18n.tr("Ahorro")
                },
                {
                    id: PowerProfile.Balanced,
                    label: I18n.tr("Equilibrado")
                }
            ].concat(PowerProfiles.hasPerformanceProfile ? [
                    {
                        id: PowerProfile.Performance,
                        label: I18n.tr("Rendimiento")
                    }
                ] : [])
            current: PowerProfiles.profile
            onPicked: id => PowerProfiles.profile = id
        }

        Text {
            width: parent.width
            text: I18n.tr("Ahorro baja el consumo y el ruido; Rendimiento deja que el procesador vaya al máximo.")
            color: Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 20 : 13
            wrapMode: Text.Wrap
        }
    }

    Card {
        visible: root.hasBattery
        width: parent.width
        title: I18n.tr("Batería")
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
                    return t ? I18n.tr("Cargando: llena en %1").arg(t) : I18n.tr("Cargando");
                }
                if (b.state === UPowerDeviceState.FullyCharged)
                    return I18n.tr("Cargada");
                const t = root.duration(b.timeToEmpty);
                return t ? I18n.tr("Quedan %1").arg(t) : "";
            }
            color: Theme.c.text
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 22 : 15
        }

        Text {
            visible: root.battery?.healthSupported ?? false
            text: I18n.tr("Salud: %1 % de la capacidad original").arg(Math.round(root.battery?.healthPercentage ?? 0))
            color: Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 20 : 13
        }
    }

    Card {
        width: parent.width
        title: I18n.tr("Bloqueo automático")
        icon: "lock_clock"
        subtitle: I18n.tr("Sin usar la compu durante")

        Segmented {
            options: [
                {
                    id: 0,
                    label: I18n.tr("Nunca")
                },
                {
                    id: 5,
                    label: I18n.tr("%1 min").arg(5)
                },
                {
                    id: 10,
                    label: I18n.tr("%1 min").arg(10)
                },
                {
                    id: 15,
                    label: I18n.tr("%1 min").arg(15)
                },
                {
                    id: 30,
                    label: I18n.tr("%1 min").arg(30)
                }
            ]
            current: Config.lockAfterMinutes
            onPicked: id => Config.setLockAfterMinutes(id)
        }
    }
}
