pragma Singleton
import QtQml
QtObject {
    property var list: [
        app("com.mitchellh.ghostty", "Ghostty", "ghostty", "Terminal"),
        app("zen", "Zen Browser", "zen", "Navegador web"),
        app("org.gnome.Nautilus", "Archivos", "nautilus", "Gestor de archivos"),
        app("code-oss", "Code - OSS", "code", "Editor de código"),
        app("spotify", "Spotify", "spotify", "Música"),
        app("android-studio", "Android Studio", "android-studio", "IDE para Android")
    ]
    function app(id, name, icon, generic) {
        return { id: id, name: name, icon: icon, genericName: generic, comment: "", keywords: [], noDisplay: false, execute: function () {} };
    }    property var applications: ({ values: list })
    function byId(id) { return list.find(e => e.id === id) ?? null; }
    function heuristicLookup(name) { return byId(name); }
}
