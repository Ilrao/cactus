import QtQuick
import Quickshell.Services.Mpris
import qs.theme
import qs.common

// Lo que está sonando (MPRIS: Spotify, el navegador, mpv), con anterior,
// reproducir o pausar y siguiente. Si no suena nada, no se muestra.
BarModule {
    id: root

    readonly property var players: Mpris.players.values
    // El que está sonando o, si no, el último que tenga algo cargado.
    readonly property var player: root.players.find(p => p.isPlaying) ?? root.players.find(p => p.trackTitle) ?? null
    readonly property bool controls: BarCatalog.option("media", "controls")

    shown: !!root.player
    implicitWidth: row.implicitWidth
    implicitHeight: 24

    component Control: Icon {
        property bool active: true
        signal tapped

        anchors.verticalCenter: parent ? parent.verticalCenter : undefined
        size: 20
        opacity: active ? 1 : 0.35

        MouseArea {
            anchors.fill: parent
            anchors.margins: -4
            enabled: parent.active
            cursorShape: Qt.PointingHandCursor
            onClicked: parent.tapped()
        }
    }

    Row {
        id: row
        anchors.verticalCenter: parent.verticalCenter
        spacing: 8

        Icon {
            anchors.verticalCenter: parent.verticalCenter
            name: root.player?.isPlaying ? "graphic_eq" : "music_note"
            size: 18
            color: Theme.c.accent
        }

        Text {
            anchors.verticalCenter: parent.verticalCenter
            width: Math.min(implicitWidth, 220)
            elide: Text.ElideRight
            text: {
                const p = root.player;
                if (!p)
                    return "";
                const title = p.trackTitle || p.identity || "Multimedia";
                return BarCatalog.option("media", "artist") && p.trackArtist ? title + " · " + p.trackArtist : title;
            }
            color: Theme.c.text
            font.family: Theme.fontBody
            font.pixelSize: Theme.fontSize

            MouseArea {
                anchors.fill: parent
                cursorShape: Qt.PointingHandCursor
                // Clic en el título: trae la ventana del reproductor.
                onClicked: if (root.player?.canRaise)
                    root.player.raise()
            }
        }

        Control {
            visible: root.controls
            name: "skip_previous"
            active: root.player?.canGoPrevious ?? false
            onTapped: root.player.previous()
        }

        Control {
            visible: root.controls
            name: root.player?.isPlaying ? "pause" : "play_arrow"
            active: root.player?.canTogglePlaying ?? false
            onTapped: root.player.togglePlaying()
        }

        Control {
            visible: root.controls
            name: "skip_next"
            active: root.player?.canGoNext ?? false
            onTapped: root.player.next()
        }
    }
}
