pragma Singleton
import QtQml
QtObject {
    property var list: [
        { id: "com.mitchellh.ghostty", name: "Ghostty", icon: "ghostty", execute: function () {} },
        { id: "zen", name: "Zen Browser", icon: "zen", execute: function () {} },
        { id: "org.gnome.Nautilus", name: "Archivos", icon: "nautilus", execute: function () {} },
        { id: "code-oss", name: "Code - OSS", icon: "code", execute: function () {} },
        { id: "spotify", name: "Spotify", icon: "spotify", execute: function () {} }
    ]
    property var applications: ({ values: list })
    function byId(id) { return list.find(e => e.id === id) ?? null; }
    function heuristicLookup(name) { return byId(name); }
}
