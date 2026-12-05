pragma Singleton
import QtQml
QtObject {
    property var screens: [{ name: "DP-1" }]
    function env(name) {
        if (name === "XDG_CONFIG_HOME") return "@CONFIG@";
        if (name === "CACTUS_PREVIEW_NOTIFS") return "@NOTIFS@";
        if (name === "USER") return "cactus";
        return "/root";
    }
    function iconPath(icon, fallback) { return "file://@ICONS@/" + icon + ".svg"; }
    function execDetached(cmd) {}
}
