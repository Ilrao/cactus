package theme

import (
	"os"
	"strings"
)

// Palette son los colores de un tema, en hex con "#".
type Palette struct {
	Name       string
	Background string
	Foreground string
	Cursor     string
	Selection  string
	// ANSI son los 16 colores de terminal: 0-7 normales y 8-15 brillantes
	// (negro, rojo, verde, amarillo, azul, magenta, cian, blanco).
	ANSI [16]string
}

// Palettes son las paletas incluidas.
var Palettes = map[string]Palette{
	"cactus-noche": {
		Name:       "cactus-noche",
		Background: "#0F1510",
		Foreground: "#E0E4DB",
		Cursor:     "#9DD59A",
		Selection:  "#2B5B35",
		ANSI: [16]string{
			"#1B211B", "#FFB4AB", "#9DD59A", "#E6C97A", "#9CC9E8", "#FFB1C8", "#A0D6C8", "#C0C9BC",
			"#4A5547", "#FFDAD6", "#B8F0B3", "#F5E1A4", "#C3E3F7", "#FFD8E4", "#C4F0E4", "#E0E4DB",
		},
	},
	"cactus-pixel": {
		Name:       "cactus-pixel",
		Background: "#1F1D36",
		Foreground: "#F4F0E6",
		Cursor:     "#A6E36F",
		Selection:  "#3F3B66",
		ANSI: [16]string{
			"#14121E", "#E8505B", "#5FBF5F", "#FFB347", "#6FA8FF", "#FF6F91", "#73EFF7", "#B8B0D0",
			"#566C86", "#FF8C94", "#A6E36F", "#F2D398", "#9CC4FF", "#FFA3B8", "#A8F5FA", "#F4F0E6",
		},
	},
}

// DefaultPalette devuelve la paleta que va con cada estilo.
func DefaultPalette(s Style) Palette {
	if s == PixelArt {
		return Palettes["cactus-pixel"]
	}
	return Palettes["cactus-noche"]
}

// Current lee el tema guardado en theme.toml (claves style y palette). Si
// no existe, devuelve el tema por defecto.
func Current(path string) (Style, Palette) {
	style, pal := MaterialExpressive, ""
	if b, err := os.ReadFile(path); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			k, v, ok := strings.Cut(l, "=")
			if !ok {
				continue
			}
			v = strings.Trim(strings.TrimSpace(v), `"`)
			switch strings.TrimSpace(k) {
			case "style":
				style = Style(v)
			case "palette":
				pal = v
			}
		}
	}
	if p, ok := Palettes[pal]; ok {
		return style, p
	}
	return style, DefaultPalette(style)
}
