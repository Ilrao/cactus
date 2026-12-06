import QtQuick
import qs.theme
import qs.common
import qs.capture

// Una captura o grabación en el notch: la cuenta regresiva del temporizador
// (con Cancelar) y, mientras graba, el tiempo, qué graba y Detener.
Item {
    id: root

    readonly property bool counting: CaptureState.countdown > 0
    readonly property bool video: CaptureState.kind === "video"

    implicitWidth: Theme.pixel ? 460 : 420
    implicitHeight: row.implicitHeight + 6

    Row {
        id: row
        width: parent.width
        spacing: 14

        Rectangle {
            id: badge
            width: 46
            height: 46
            radius: Theme.radius(23)
            color: Theme.mix(Theme.notch, Theme.c.accent2, root.counting ? 0.15 : 0.25)
            border.width: Theme.pixel ? 3 : 0
            border.color: Theme.c.shadow

            Text {
                visible: root.counting
                anchors.centerIn: parent
                text: CaptureState.countdown
                color: Theme.c.accent2
                font.family: Theme.fontDisplay
                font.pixelSize: Theme.pixel ? 16 : 22
                font.weight: Font.Bold
            }

            Rectangle {
                visible: !root.counting
                anchors.centerIn: parent
                width: 14
                height: 14
                radius: Theme.radius(7)
                color: Theme.c.accent2

                SequentialAnimation on opacity {
                    running: CaptureState.recording && Theme.animMs > 0
                    loops: Animation.Infinite
                    NumberAnimation {
                        to: 0.3
                        duration: 700
                    }
                    NumberAnimation {
                        to: 1
                        duration: 700
                    }
                }
            }
        }

        Column {
            width: parent.width - badge.width - action.width - 28
            anchors.verticalCenter: parent.verticalCenter
            spacing: 2

            Text {
                width: parent.width
                text: root.counting ? (root.video ? I18n.tr("Grabación en %1 s") : I18n.tr("Captura en %1 s")).arg(CaptureState.countdown) : (CaptureState.starting ? I18n.tr("Empezando a grabar…") : I18n.tr("Grabando · %1").arg(CaptureState.elapsed))
                color: Theme.notchFg
                font.family: Theme.fontDisplay
                font.pixelSize: Theme.pixel ? 11 : 16
                font.weight: Font.DemiBold
                elide: Text.ElideRight
            }

            Text {
                width: parent.width
                text: {
                    const parts = [CaptureState.recordLabel || (CaptureState.areas.find(a => a.id === CaptureState.area)?.label ?? "")];
                    if (root.video) {
                        parts.push((CaptureState.settings.fps ?? 60) + " fps");
                        parts.push(CaptureState.audioMode.label.toLowerCase());
                    }
                    return parts.filter(p => p !== "").join(" · ");
                }
                color: Theme.notchFgDim
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 19 : 13
                elide: Text.ElideRight
            }
        }

        // Detener (grabando) o Cancelar (contando).
        Item {
            id: action
            anchors.verticalCenter: parent.verticalCenter
            width: actionRow.implicitWidth + 28
            height: 40
            Accessible.role: Accessible.Button
            Accessible.name: actionText.text

            Rectangle {
                anchors.fill: parent
                radius: Theme.radius(20)
                color: root.counting ? Theme.notchRaised : Theme.c.accent2
                border.width: Theme.pixel ? 2 : 0
                border.color: Theme.c.shadow
            }

            Row {
                id: actionRow
                anchors.centerIn: parent
                spacing: 6

                Icon {
                    anchors.verticalCenter: parent.verticalCenter
                    name: root.counting ? "close" : "stop"
                    size: 18
                    filled: true
                    color: root.counting ? Theme.notchFg : Theme.c.onAccent
                }

                Text {
                    id: actionText
                    anchors.verticalCenter: parent.verticalCenter
                    text: root.counting ? I18n.tr("Cancelar") : I18n.tr("Detener")
                    color: root.counting ? Theme.notchFg : Theme.c.onAccent
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 18 : 14
                    font.weight: Font.DemiBold
                }
            }

            MouseArea {
                anchors.fill: parent
                cursorShape: Qt.PointingHandCursor
                onClicked: CaptureState.stop()
            }
        }
    }
}
