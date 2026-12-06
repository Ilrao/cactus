import QtQuick
import Quickshell.Services.Mpris
import qs.theme
import qs.common

// El reproductor: carátula, título, artista y disco, el avance y los
// controles. Sin nada sonando, lo dice.
Item {
    id: root

    readonly property var players: Mpris.players.values
    readonly property var player: root.players.find(p => p.isPlaying) ?? root.players.find(p => p.trackTitle) ?? null

    implicitWidth: 300
    implicitHeight: column.implicitHeight

    function clock(s) {
        s = Math.max(0, Math.floor(s || 0));
        return Math.floor(s / 60) + ":" + String(s % 60).padStart(2, "0");
    }

    // Quickshell no avisa solo cuánto avanzó: se pide cada segundo.
    Timer {
        interval: 1000
        running: !!root.player && root.player.isPlaying
        repeat: true
        onTriggered: root.player.positionChanged()
    }

    Column {
        id: column
        width: parent.width
        spacing: 12

        Text {
            visible: !root.player
            width: parent.width
            topPadding: 12
            bottomPadding: 12
            horizontalAlignment: Text.AlignHCenter
            text: I18n.tr("No suena nada")
            color: Theme.notchFgDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 20 : 14
        }

        Row {
            visible: !!root.player
            width: parent.width
            spacing: 12

            Rectangle {
                width: 64
                height: 64
                radius: Theme.radius(14)
                color: Theme.mix(Theme.c.surfaceHighest, Theme.c.accent2, 0.4)
                clip: true

                CoverArt {
                    id: cover
                    anchors.fill: parent
                    visible: (root.player?.trackArtUrl ?? "") !== "" && cover.ready
                    source: root.player?.trackArtUrl ?? ""
                    radius: parent.radius
                }

                Icon {
                    visible: !cover.visible
                    anchors.centerIn: parent
                    name: "music_note"
                    size: 30
                    color: Theme.c.text
                }
            }

            Column {
                anchors.verticalCenter: parent.verticalCenter
                width: parent.width - 76
                spacing: 2

                Text {
                    text: root.player?.identity ?? ""
                    color: Theme.notchFgDim
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 15 : 11
                }

                Text {
                    width: parent.width
                    elide: Text.ElideRight
                    text: root.player?.trackTitle || I18n.tr("Sin título")
                    color: Theme.notchFg
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 20 : 15
                    font.weight: Font.Medium
                }

                Text {
                    width: parent.width
                    elide: Text.ElideRight
                    text: [root.player?.trackArtist, root.player?.trackAlbum].filter(s => !!s).join(" · ")
                    color: Theme.notchFgDim
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 17 : 12
                }
            }
        }

        Column {
            visible: !!root.player && (root.player.length ?? 0) > 0
            width: parent.width
            spacing: 4

            Rectangle {
                width: parent.width
                height: 6
                radius: Theme.radius(3)
                color: Theme.notchTrack

                Rectangle {
                    width: parent.width * Math.max(0, Math.min(1, (root.player?.position ?? 0) / Math.max(1, root.player?.length ?? 1)))
                    height: parent.height
                    radius: parent.radius
                    color: Theme.notchAccent
                }
            }

            Item {
                width: parent.width
                height: 14

                Text {
                    text: root.clock(root.player?.position)
                    color: Theme.notchFgDim
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 15 : 10
                }

                Text {
                    anchors.right: parent.right
                    text: root.clock(root.player?.length)
                    color: Theme.notchFgDim
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 15 : 10
                }
            }
        }

        Row {
            visible: !!root.player
            anchors.horizontalCenter: parent.horizontalCenter
            spacing: 14

            component Control: Rectangle {
                property string icon
                property bool big: false
                property bool active: true
                signal tapped
                anchors.verticalCenter: parent ? parent.verticalCenter : undefined
                width: big ? 52 : 36
                height: 36
                radius: Theme.radius(big ? 14 : 18)
                color: big ? Theme.notchAccent : (controlArea.containsMouse ? Theme.notchTrack : Theme.notchRaised)
                opacity: active ? 1 : 0.4

                Icon {
                    anchors.centerIn: parent
                    name: parent.icon
                    size: 20
                    filled: parent.big
                    color: parent.big ? Theme.notchOnAccent : Theme.notchFg
                }

                MouseArea {
                    id: controlArea
                    anchors.fill: parent
                    enabled: parent.active
                    hoverEnabled: true
                    cursorShape: Qt.PointingHandCursor
                    onClicked: parent.tapped()
                }
            }

            Control {
                icon: "skip_previous"
                active: root.player?.canGoPrevious ?? false
                onTapped: root.player.previous()
            }

            Control {
                big: true
                icon: root.player?.isPlaying ? "pause" : "play_arrow"
                active: root.player?.canTogglePlaying ?? false
                onTapped: root.player.togglePlaying()
            }

            Control {
                icon: "skip_next"
                active: root.player?.canGoNext ?? false
                onTapped: root.player.next()
            }
        }
    }
}
