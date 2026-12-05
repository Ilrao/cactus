pragma Singleton
import QtQuick
// Simulación: dos apps en la bandeja.
QtObject {
    property var items: ({ values: [
        { id: "spotify", title: "Spotify", icon: "file://@ICONS@/spotify.svg", hasMenu: true, onlyMenu: false },
        { id: "code", title: "Code", icon: "file://@ICONS@/code.svg", hasMenu: true, onlyMenu: false }
    ] })
}
