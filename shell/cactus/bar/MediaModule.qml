import QtQuick
import Quickshell.Services.Mpris
import qs.theme
import qs.common

// Lo que está sonando (MPRIS: Spotify, el navegador, mpv): la carátula (o
// una nota), el título y, abajo, el artista. Clic para el reproductor (un
// panel del notch). Clásico suma anterior, pausa y siguiente; Compacto,
// solo título; Oculto sin música desaparece si no suena nada.
BarModule {
    id: root

    readonly property var players: Mpris.players.values
    // El que está sonando o, si no, el último que tenga algo cargado.
    readonly property var player: root.players.find(p => p.isPlaying) ?? root.players.find(p => p.trackTitle) ?? null
    readonly property string style: root.styleOverride || BarCatalog.moduleStyle("media")
    readonly property string art: BarCatalog.option("media", "cover") ? (root.player?.trackArtUrl ?? "") : ""

    shown: !!root.player && (root.style !== "hidden" || root.player.isPlaying)
    implicitWidth: row.implicitWidth
    implicitHeight: 24

    component Control: Icon {
        property bool active: true
        signal tapped
        anchors.verticalCenter: parent ? parent.verticalCenter : undefined
        size: 18
        color: root.fg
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

        // La carátula o una nota sobre el color terciario.
        Rectangle {
            id: square
            anchors.verticalCenter: parent.verticalCenter
            width: Math.min(24, BarCatalog.pillHeight - 10)
            height: width
            radius: Theme.radius(7)
            color: Theme.mix(Theme.c.surfaceHighest, Theme.c.accent2, 0.4)
            clip: true

            CoverArt {
                id: cover
                anchors.fill: parent
                visible: root.art !== "" && cover.ready
                source: root.art
                radius: parent.radius
            }

            Icon {
                visible: !cover.visible
                anchors.centerIn: parent
                name: root.player?.isPlaying ? "graphic_eq" : "music_note"
                size: 14
                color: Theme.c.text
            }
        }

        Column {
            id: titles
            anchors.verticalCenter: parent.verticalCenter
            spacing: -1

            Text {
                width: Math.min(implicitWidth, 180)
                elide: Text.ElideRight
                text: root.player ? (root.player.trackTitle || root.player.identity || I18n.tr("Multimedia")) : ""
                color: root.fg
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 17 : 12
                font.weight: Font.Medium
            }

            Text {
                visible: root.style !== "compact" && BarCatalog.pillHeight >= 30
                width: Math.min(implicitWidth, 180)
                elide: Text.ElideRight
                text: root.player ? [root.player.trackArtist, root.player.isPlaying ? I18n.tr("reproduciendo") : I18n.tr("en pausa")].filter(s => !!s).join(" · ") : ""
                color: root.fgDim
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 14 : 10
            }
        }

        Control {
            visible: root.style === "classic"
            name: "skip_previous"
            active: root.player?.canGoPrevious ?? false
            onTapped: root.player.previous()
        }

        Control {
            visible: root.style === "classic"
            name: root.player?.isPlaying ? "pause" : "play_arrow"
            active: root.player?.canTogglePlaying ?? false
            onTapped: root.player.togglePlaying()
        }

        Control {
            visible: root.style === "classic"
            name: "skip_next"
            active: root.player?.canGoNext ?? false
            onTapped: root.player.next()
        }
    }

    // Clic en la carátula o el título: el reproductor.
    MouseArea {
        x: 0
        width: square.width + 8 + titles.width
        height: parent.height
        cursorShape: Qt.PointingHandCursor
        onClicked: root.openPanel("media")
    }
}
