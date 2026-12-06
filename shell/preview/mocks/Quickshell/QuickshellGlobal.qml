pragma Singleton
import QtQml
QtObject {
    property var screens: [{ name: "DP-1", x: 0, y: 0, width: 1440, height: 900 }]
    // Pedido de polkit de ejemplo (ver Services/Polkit/PolkitAgent.qml).
    property string previewPolkit: ""
    property var polkitAnswers: []
    function env(name) {
        if (name === "XDG_CONFIG_HOME") return "@CONFIG@";
        if (name === "CACTUS_PREVIEW_NOTIFS") return "@NOTIFS@";
        if (name === "USER") return "cactus";
        return "/root";
    }
    function iconPath(icon, fallback) { return "file://@ICONS@/" + icon + ".svg"; }
    function execDetached(cmd) {}
}
