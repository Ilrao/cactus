pragma Singleton

import QtQuick
import Quickshell
import Quickshell.Io
import qs.config

// Colores, formas y letras según el tema: el estilo sale de
// ~/.config/cactus/theme.toml y los colores de palette.json (la paleta ya
// resuelta, también la de "Del fondo"). Si cambian, la shell se actualiza
// en el momento. El panel de Temas puede mostrar otro tema de prueba con
// preview() hasta aplicarlo o descartarlo.
Singleton {
    id: root

    property string savedStyle: "m3-expressive"
    property string paletteName: ""
    property var savedColors: null
    property bool savedLight: false

    // Vista previa del panel de Temas.
    property string previewStyle: ""
    property var previewColors: null
    property bool previewLight: false
    readonly property bool previewing: previewStyle !== "" || previewColors !== null

    readonly property string style: previewStyle || savedStyle
    readonly property bool pixel: style === "pixel-art"
    readonly property bool light: previewColors ? previewLight : savedLight

    function preview(style, colors, light) {
        root.previewStyle = style;
        root.previewColors = colors;
        root.previewLight = light;
    }

    function discardPreview() {
        root.previewStyle = "";
        root.previewColors = null;
    }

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
                shadow: "#000000",
                decor: "#16211A",
                decor2: "#1A261D"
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
                shadow: "#0C0B14",
                decor: "#2A2547",
                decor2: "#332D57"
            }
        })
    // Sin palette.json (antes del primer cactus setup), la del estilo.
    readonly property var c: previewColors ?? savedColors ?? palettes[paletteName] ?? palettes[pixel ? "cactus-pixel" : "cactus-noche"]

    // Letras: Roboto Flex en Material 3 Expressive; VT323 y Press Start 2P en Pixel Art.
    readonly property string fontBody: pixel ? "VT323" : "Roboto Flex"
    readonly property string fontDisplay: pixel ? "Press Start 2P" : "Roboto Flex"
    readonly property int fontSize: pixel ? 20 : 14
    // Íconos de Material Symbols: Rounded en Material; Sharp (rectos) en Pixel Art.
    readonly property string fontIcon: pixel ? "Material Symbols Sharp" : "Material Symbols Rounded"

    // Mezcla dos colores: t = 0 es a, t = 1 es b.
    function mix(a, b, t) {
        // Qt.lighter(x, 1) convierte "#rrggbb" en color (Qt.color no está en Qt 6.4).
        const x = Qt.lighter(a, 1), y = Qt.lighter(b, 1);
        return Qt.rgba(x.r + (y.r - x.r) * t, x.g + (y.g - x.g) * t, x.b + (y.b - x.b) * t, 1);
    }

    // El notch: la franja oscura del centro de la barra y los paneles que se
    // despliegan desde ahí (notificaciones, calendario, red…). Es oscuro
    // también en las paletas claras, como un recorte de la pantalla.
    readonly property color notch: light ? mix(c.text, "#000000", 0.25) : mix(c.bg, "#000000", 0.45)
    readonly property color notchFg: light ? c.bg : c.text
    readonly property color notchFgDim: mix(notchFg, notch, 0.3)
    // Tarjetas y botones dentro del notch, y el elemento elegido.
    readonly property color notchRaised: mix(notch, notchFg, 0.08)
    readonly property color notchTrack: mix(notch, notchFg, 0.16)
    readonly property color notchActive: mix(notch, c.accent, 0.22)

    // Pixel Art: bordes de 4 px y sombra dura; Material: esquinas redondeadas.
    readonly property int border: pixel ? 4 : 0
    readonly property int shadowOffset: pixel ? 6 : 0
    function radius(size) {
        return pixel ? 0 : size;
    }
    // Animaciones elásticas en Material; por cuadros (sin interpolar) en Pixel Art.
    // Config.animations en false (Ajustes → Dock y animaciones) las apaga todas.
    readonly property int animMs: pixel || !Config.animations ? 0 : 280
    // Entrada y salida de ventanas (panel, launcher, notificaciones): en
    // Material, con rebote suave al entrar; en Pixel Art, cortas y por cuadros.
    readonly property int enterMs: !Config.animations ? 0 : (pixel ? 180 : 420)
    readonly property int exitMs: !Config.animations ? 0 : (pixel ? 140 : 220)
    // Pixel Art avanza a saltos (4 cuadros), como un sprite.
    function frames(t) {
        return pixel ? Math.round(Math.max(0, Math.min(1, t)) * 4) / 4 : t;
    }

    function parse(text) {
        for (const line of text.split("\n")) {
            const m = line.match(/^\s*(\w+)\s*=\s*"([^"]*)"/);
            if (!m)
                continue;
            if (m[1] === "style")
                root.savedStyle = m[2];
            else if (m[1] === "palette")
                root.paletteName = m[2];
        }
    }

    readonly property string dir: (Quickshell.env("XDG_CONFIG_HOME") || Quickshell.env("HOME") + "/.config") + "/cactus"

    FileView {
        path: root.dir + "/theme.toml"
        watchChanges: true
        onFileChanged: reload()
        onLoaded: root.parse(text())
    }

    FileView {
        path: root.dir + "/palette.json"
        watchChanges: true
        onFileChanged: reload()
        onLoaded: {
            try {
                const p = JSON.parse(text());
                if (p.shell && p.shell.bg) {
                    root.savedColors = p.shell;
                    root.savedLight = !!p.light;
                }
            } catch (e) {}
        }
    }
}
