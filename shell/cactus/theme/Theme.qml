pragma Singleton

import QtQuick
import Quickshell
import Quickshell.Io

// Colores, formas y letras según el tema de ~/.config/cactus/theme.toml.
// Si el archivo cambia, la shell se actualiza en el momento.
Singleton {
    id: root

    property string style: "m3-expressive"
    property string paletteName: ""
    readonly property bool pixel: style === "pixel-art"

    readonly property var palettes: ({
            "cactus-noche": {
                bg: "#0F1510",
                surface: "#1B211B",
                surfaceHigh: "#252B24",
                surfaceHighest: "#30362F",
                text: "#E0E4DB",
                textDim: "#B5BEB1",
                accent: "#9DD59A",
                onAccent: "#0A3817",
                accentContainer: "#2B5B35",
                onAccentContainer: "#B8F0B3",
                accent2: "#FFB1C8",
                outline: "#4A5547",
                shadow: "#000000"
            },
            "cactus-pixel": {
                bg: "#1F1D36",
                surface: "#2E2B4F",
                surfaceHigh: "#3F3B66",
                surfaceHighest: "#4A4577",
                text: "#F4F0E6",
                textDim: "#B8B0D0",
                accent: "#A6E36F",
                onAccent: "#14121E",
                accentContainer: "#3F3B66",
                onAccentContainer: "#A6E36F",
                accent2: "#FF6F91",
                outline: "#14121E",
                shadow: "#0C0B14"
            }
        })
    readonly property var c: palettes[paletteName] ?? palettes[pixel ? "cactus-pixel" : "cactus-noche"]

    // Letras: Roboto Flex en Material 3 Expressive; VT323 y Press Start 2P en Pixel Art.
    readonly property string fontBody: pixel ? "VT323" : "Roboto Flex"
    readonly property string fontDisplay: pixel ? "Press Start 2P" : "Roboto Flex"
    readonly property int fontSize: pixel ? 20 : 14

    // Pixel Art: bordes de 4 px y sombra dura; Material: esquinas redondeadas.
    readonly property int border: pixel ? 4 : 0
    readonly property int shadowOffset: pixel ? 6 : 0
    function radius(size) {
        return pixel ? 0 : size;
    }
    // Animaciones elásticas en Material; por cuadros (sin interpolar) en Pixel Art.
    readonly property int animMs: pixel ? 0 : 280

    function parse(text) {
        for (const line of text.split("\n")) {
            const m = line.match(/^\s*(\w+)\s*=\s*"([^"]*)"/);
            if (!m)
                continue;
            if (m[1] === "style")
                root.style = m[2];
            else if (m[1] === "palette")
                root.paletteName = m[2];
        }
    }

    FileView {
        path: (Quickshell.env("XDG_CONFIG_HOME") || Quickshell.env("HOME") + "/.config") + "/cactus/theme.toml"
        watchChanges: true
        onFileChanged: reload()
        onLoaded: root.parse(text())
    }
}
