pragma Singleton
import QtQuick
// Simulación: un reproductor sonando.
QtObject {
    property QtObject spotify: QtObject {
        property string identity: "Spotify"
        property string trackTitle: "De música ligera"
        property string trackArtist: "Soda Stereo"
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
