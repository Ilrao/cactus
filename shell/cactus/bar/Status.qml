import QtQuick
import Quickshell
import Quickshell.Services.Pipewire
import Quickshell.Services.UPower
import qs.theme
import qs.config
import qs.common
import qs.notifications

// Volumen (rueda para cambiarlo, clic para silenciar), batería y el botón
// de Tuna.
Row {
    id: root

    spacing: 12

    readonly property var sink: Pipewire.defaultAudioSink
    readonly property var battery: UPower.displayDevice

    PwObjectTracker {
        objects: [root.sink]
    }

    Pill {
        Text {
            id: volume
            anchors.verticalCenter: parent.verticalCenter
            text: {
                const audio = root.sink?.audio;
                if (!audio)
                    return "Sin audio";
                return audio.muted ? "Silencio" : "Vol " + Math.round(audio.volume * 100) + "%";
            }
            color: root.sink?.audio?.muted ? Theme.c.textDim : Theme.c.text
            font.family: Theme.fontBody
            font.pixelSize: Theme.fontSize

            MouseArea {
                anchors.fill: parent
                anchors.margins: -8
                onClicked: if (root.sink?.audio)
                    root.sink.audio.muted = !root.sink.audio.muted
                onWheel: wheel => {
                    const audio = root.sink?.audio;
                    if (!audio)
                        return;
                    const step = wheel.angleDelta.y > 0 ? 0.05 : -0.05;
                    audio.volume = Math.max(0, Math.min(1, audio.volume + step));
                }
            }
        }

        Text {
            visible: root.battery?.isLaptopBattery ?? false
            anchors.verticalCenter: parent.verticalCenter
            text: {
                const b = root.battery;
                if (!b)
                    return "";
                const charging = b.state === UPowerDeviceState.Charging;
                return (charging ? "Cargando " : "Batería ") + Math.round(b.percentage * 100) + "%";
            }
            color: (root.battery?.percentage ?? 1) < 0.15 ? Theme.c.accent2 : Theme.c.text
            font.family: Theme.fontBody
            font.pixelSize: Theme.fontSize
        }
    }

    // Campanita: cantidad de notificaciones; abre el centro.
    Pill {
        padding: 14

        Text {
            anchors.verticalCenter: parent.verticalCenter
            text: Notifs.dnd ? "No molestar" : (Notifs.all.length > 0 ? Notifs.all.length + (Notifs.all.length === 1 ? " aviso" : " avisos") : "Sin avisos")
            color: Notifs.all.length > 0 && !Notifs.dnd ? Theme.c.accent : Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.fontSize

            MouseArea {
                anchors.fill: parent
                anchors.margins: -10
                cursorShape: Qt.PointingHandCursor
                onClicked: Notifs.centerOpen = !Notifs.centerOpen
            }
        }
    }

    // Botón de Tuna: abre la ventana para escribirle.
    Rectangle {
        anchors.verticalCenter: parent.verticalCenter
        width: 44
        height: 44
        radius: Theme.radius(22)
        color: Theme.c.accent
        border.width: Theme.border
        border.color: Theme.c.outline

        Text {
            anchors.centerIn: parent
            text: "T"
            color: Theme.c.onAccent
            font.family: Theme.fontDisplay
            font.pixelSize: Theme.pixel ? 14 : 20
            font.weight: Font.Bold
        }

        MouseArea {
            anchors.fill: parent
            cursorShape: Qt.PointingHandCursor
            onClicked: Quickshell.execDetached(Config.tuna)
        }
    }
}
