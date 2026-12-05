pragma Singleton

import QtQuick
import Quickshell
import Quickshell.Io
import qs.theme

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
        },
        {
            id: "themes",
            label: "Temas",
            glyph: "T"
        }
    ]

    // Al abrir Temas desde Mod+W, la página baja hasta los fondos.
    property bool focusWallpapers: false

    // Al cerrar el panel, un tema que se estaba probando se descarta.
    onOpenChanged: if (!open)
        Theme.discardPreview()

    function show(section) {
        if (section && root.sections.some(s => s.id === section))
            root.section = section;
        root.open = true;
    }

    function showWallpapers() {
        root.focusWallpapers = true;
        root.show("themes");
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

        // display, sound, network, bluetooth, power, fans, rgb o themes.
        function open(section: string): void {
            root.show(section);
        }

        // Temas, en los fondos de pantalla (Mod+W).
        function wallpaper(): void {
            root.showWallpapers();
        }
    }
}
