pragma Singleton
import QtQml
QtObject {
    property var screens: [{ name: "DP-1" }]
    function env(name) { return name === "XDG_CONFIG_HOME" ? "@CONFIG@" : "/root"; }
    function iconPath(icon, fallback) { return "file://@ICONS@/" + icon + ".svg"; }
    function execDetached(cmd) {}
}
