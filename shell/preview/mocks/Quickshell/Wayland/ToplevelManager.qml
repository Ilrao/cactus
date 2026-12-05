pragma Singleton
import QtQml
// Simulación: una terminal enfocada, un navegador y Spotify (no fijado).
QtObject {
    property var toplevels: ({ values: [
        { appId: "com.mitchellh.ghostty", activated: true, activate: function () {} },
        { appId: "zen", activated: false, activate: function () {} },
        { appId: "spotify", activated: false, activate: function () {} }
    ] })
}
