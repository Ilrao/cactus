pragma Singleton

import QtQuick
import Quickshell
import Quickshell.Io

// Estado del panel de control. Se abre con Mod+S, desde la barra o con
// `qs -c cactus ipc call panel open <sección>`.
Singleton {
    id: root

    property bool open: false
    property string section: "display"

    readonly property var sections: [
        {
            id: "display",
            label: "Pantalla",
            glyph: "P"
        },
        {
            id: "sound",
            label: "Sonido",
            glyph: "S"
        },
        {
            id: "network",
            label: "Red",
            glyph: "R"
        },
        {
            id: "bluetooth",
            label: "Bluetooth",
            glyph: "B"
        },
        {
            id: "power",
            label: "Energía",
            glyph: "E"
        },
        {
            id: "fans",
            label: "Coolers",
            glyph: "C"
        },
        {
            id: "rgb",
            label: "RGB",
            glyph: "L"
        }
    ]

    function show(section) {
        if (section && root.sections.some(s => s.id === section))
            root.section = section;
        root.open = true;
    }

    IpcHandler {
        target: "panel"

        function toggle(): void {
            root.open = !root.open;
        }

        function show(): void {
            root.show("");
        }

        function hide(): void {
            root.open = false;
        }

        // display, sound, network, bluetooth, power, fans o rgb.
        function open(section: string): void {
            root.show(section);
        }
    }
}
