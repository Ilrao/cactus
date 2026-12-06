import QtQuick
import qs.theme
import qs.common
import qs.capture

// Botón de capturas: abre el selector (como Impr Pant). Mientras graba se
// estira y muestra el tiempo con un punto que late; tocarlo detiene.
BarModule {
    id: root

    // Lo pone la barra: true si el grupo es solo de botones (sin píldora).
    property bool round: false
    readonly property bool busy: CaptureState.recording || CaptureState.starting
    readonly property int size: root.round ? BarCatalog.pillHeight : BarCatalog.pillHeight - 8

    implicitWidth: root.busy ? time.implicitWidth + root.size : root.size
    implicitHeight: root.size

    Behavior on implicitWidth {
        NumberAnimation {
            duration: Theme.animMs
            easing.type: Easing.OutBack
        }
    }

    Accessible.role: Accessible.Button
    Accessible.name: root.busy ? I18n.tr("Detener la grabación") : I18n.tr("Capturar la pantalla")

    Rectangle {
        anchors.fill: parent
        radius: Theme.radius(area.containsMouse && !root.busy ? Math.round(height * 0.3) : height / 2)
        color: root.busy ? Theme.c.accent2 : Theme.mix(Theme.c.surfaceHighest, Theme.c.accent, 0.15)
        border.width: Theme.hard ? 2 : 0
        border.color: Theme.c.outline

        Behavior on radius {
            NumberAnimation {
                duration: Theme.animMs
                easing.type: Easing.OutBack
            }
        }
    }

    Icon {
        visible: !root.busy
        anchors.centerIn: parent
        name: "screenshot_region"
        size: Math.round(root.size * 0.55)
        filled: true
        color: Theme.c.text
    }

    Row {
        visible: root.busy
        anchors.centerIn: parent
        spacing: 6

        Rectangle {
            anchors.verticalCenter: parent.verticalCenter
            width: 8
            height: 8
            radius: Theme.radius(4)
            color: Theme.c.onAccent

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

        Text {
            id: time
            anchors.verticalCenter: parent.verticalCenter
            text: CaptureState.elapsed
            color: Theme.c.onAccent
            font.family: Theme.fontBody
            font.pixelSize: root.fontSize
            font.weight: Font.DemiBold
        }
    }

    MouseArea {
        id: area
        anchors.fill: parent
        hoverEnabled: true
        cursorShape: Qt.PointingHandCursor
        onClicked: root.busy ? CaptureState.stop() : CaptureState.show("photo")
    }
}
