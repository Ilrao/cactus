pragma Singleton
import QtQuick
// Simulación: un reproductor sonando.
QtObject {
    property QtObject spotify: QtObject {
        property string identity: "Spotify"
        property string trackTitle: "De música ligera"
        property string trackArtist: "Soda Stereo"
        // Carátula de ejemplo (un dibujo abstracto, no la del disco).
        property string trackArtUrl: "file://@DATA@/cover.png"
        property bool isPlaying: true
        property bool canTogglePlaying: true
        property bool canGoNext: true
        property bool canGoPrevious: true
        property bool canRaise: true
        function togglePlaying() { isPlaying = !isPlaying; }
        function next() {}
        function previous() {}
        function raise() {}
    }
    property var players: ({ values: [spotify] })
}
