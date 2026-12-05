import QtQuick
import Quickshell.Services.Mpris
import qs.theme
import qs.common

// Lo que está sonando (MPRIS: Spotify, el navegador, mpv), con anterior,
// reproducir o pausar y siguiente. Si no suena nada, no se muestra. Con la
// opción "cover", la tapa del disco va de fondo (desenfocada, bajo una capa
// del color de la barra para que el texto se lea) y chiquita al lado del
// título.
BarModule {
    id: root

    readonly property var players: Mpris.players.values
    // El que está sonando o, si no, el último que tenga algo cargado.
    readonly property var player: root.players.find(p => p.isPlaying) ?? root.players.find(p => p.trackTitle) ?? null
    readonly property bool controls: BarCatalog.option("media", "controls")
    readonly property string art: root.player?.trackArtUrl ?? ""
    readonly property bool showCover: root.art !== "" && BarCatalog.option("media", "cover")
    readonly property int pad: root.showCover ? 12 : 0

    shown: !!root.player
    fillsPill: root.showCover
    implicitWidth: row.implicitWidth + root.pad * 2
    implicitHeight: root.showCover ? Math.max(24, BarCatalog.pillHeight - (Theme.border + 4) * 2) : 24

    // Fondo: la carátula desenfocada y, encima, el color de la barra al 70 %
    // (con una tapa blanca o negra, el texto sigue pasando el 4,5:1 de WCAG).
    Item {
        anchors.fill: parent
        visible: root.showCover

        CoverArt {
            anchors.fill: parent
            source: root.art
            radius: Theme.radius(height / 2)
            blurred: true
        }

        Rectangle {
            anchors.fill: parent
            radius: Theme.radius(height / 2)
            color: Theme.c.surface
            opacity: 0.7
        }
    }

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
        x: root.pad
        anchors.verticalCenter: parent.verticalCenter
        spacing: 8

        // La tapa chiquita; si todavía no cargó (o no hay), el ícono.
        CoverArt {
            id: thumb
            visible: root.showCover && thumb.ready
            anchors.verticalCenter: parent.verticalCenter
            width: 20
            height: 20
            source: root.art
            radius: Theme.radius(6)
        }

        Icon {
            visible: !thumb.visible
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
