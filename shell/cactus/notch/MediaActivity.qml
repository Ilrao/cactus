import QtQuick
import Quickshell.Services.Mpris
import qs.theme
import qs.common

// Lo que empezó a sonar, unos segundos en el notch: carátula, título,
// artista y un ecualizador que se mueve mientras suena. Tocándolo se abre
// el reproductor.
Item {
    id: root

    property var player: null

    implicitWidth: Theme.pixel ? 420 : 380
    implicitHeight: row.implicitHeight + 6

    Row {
        id: row
        width: parent.width
        spacing: 14

        Rectangle {
            id: art
            width: 52
            height: 52
            radius: Theme.radius(14)
            color: Theme.notchRaised
            clip: true
            border.width: Theme.pixel ? 3 : 0
            border.color: Theme.c.accent

            Icon {
                anchors.centerIn: parent
                visible: !cover.ready
                name: "album"
                size: 26
                filled: true
                color: Theme.c.accent
            }

            CoverArt {
                id: cover
                anchors.fill: parent
                radius: Theme.radius(14)
                source: root.player?.trackArtUrl ?? ""
            }
        }

        Column {
            width: parent.width - art.width - eq.width - 28
            anchors.verticalCenter: parent.verticalCenter
            spacing: 2

            Text {
                width: parent.width
                text: root.player?.trackTitle || "Sin título"
                color: Theme.notchFg
                font.family: Theme.pixel ? Theme.fontDisplay : Theme.fontBody
                font.pixelSize: Theme.pixel ? 11 : 16
                font.weight: Font.DemiBold
                elide: Text.ElideRight
            }

            Text {
                width: parent.width
                text: root.player?.trackArtist || root.player?.identity || ""
                color: Theme.notchFgDim
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 19 : 13
                elide: Text.ElideRight
            }
        }

        // Ecualizador.
        Row {
            id: eq
            anchors.verticalCenter: parent.verticalCenter
            height: 26
            spacing: 3

            property int tick: 0

            Timer {
                interval: Theme.pixel ? 200 : 140
                repeat: true
                running: !!root.player && root.player.isPlaying && root.visible
                onTriggered: eq.tick++
            }

            Repeater {
                model: 4

                delegate: Rectangle {
                    required property int index
                    readonly property real amount: !root.player || !root.player.isPlaying ? 0.2 : 0.3 + 0.7 * Math.abs(Math.sin(eq.tick * 0.8 + index * 1.9))
                    anchors.bottom: parent.bottom
                    width: Theme.pixel ? 5 : 4
                    height: Theme.pixel ? Math.ceil(eq.height * amount / 5) * 5 : eq.height * amount
                    radius: Theme.radius(2)
                    color: Theme.c.accent2

                    Behavior on height {
                        enabled: !Theme.pixel
                        NumberAnimation {
                            duration: 120
                        }
                    }
                }
            }
        }
    }
}
