import QtQuick
import Quickshell
import Quickshell.Wayland
import qs.theme

// Mientras se graba una región (o se cuenta para grabarla), un borde
// alrededor, por fuera: no sale en el video. No recibe clics ni teclado.
PanelWindow {
    id: win

    required property var modelData
    screen: modelData

    readonly property real sx: modelData?.x ?? 0
    readonly property real sy: modelData?.y ?? 0
    readonly property var r: CaptureState.recordRect
    readonly property bool here: r !== null && r.x < win.sx + win.width && r.x + r.width > win.sx && r.y < win.sy + win.height && r.y + r.height > win.sy

    visible: win.here && (CaptureState.recording || CaptureState.starting || CaptureState.countdown > 0)
    anchors {
        top: true
        bottom: true
        left: true
        right: true
    }
    exclusionMode: ExclusionMode.Ignore
    color: "transparent"
    mask: Region {}
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.keyboardFocus: WlrKeyboardFocus.None
    WlrLayershell.namespace: "cactus-capture-frame"

    Rectangle {
        visible: win.r !== null
        x: (win.r?.x ?? 0) - win.sx - 4
        y: (win.r?.y ?? 0) - win.sy - 4
        width: (win.r?.width ?? 0) + 8
        height: (win.r?.height ?? 0) + 8
        color: "transparent"
        border.width: 2
        border.color: Theme.c.accent2

        // Late mientras graba.
        SequentialAnimation on opacity {
            running: CaptureState.recording && Theme.animMs > 0
            loops: Animation.Infinite
            NumberAnimation {
                to: 0.35
                duration: 900
            }
            NumberAnimation {
                to: 1
                duration: 900
            }
        }
    }
}
