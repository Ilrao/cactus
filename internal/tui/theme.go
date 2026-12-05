package tui

import "github.com/charmbracelet/lipgloss"

// theme es el aspecto de la TUI. Sigue al estilo elegido en el instalador:
// al cambiar de Material 3 Expressive a Pixel Art, la TUI cambia con él.
type theme struct {
	border     lipgloss.Border
	accent     lipgloss.Color // títulos, logo, valores elegidos
	accent2    lipgloss.Color // avisos
	text       lipgloss.Color
	dim        lipgloss.Color
	selBg      lipgloss.Color
	selFg      lipgloss.Color
	marker     string // prefijo de la fila seleccionada
	radioOn    string
	radioOff   string
	checkOn    string
	checkOff   string
	logoColors map[rune]lipgloss.Color // color de cada letra de logoPixels
	logoEmpty  lipgloss.Color          // el cactus todavía sin colorear (instalando)
}

var m3Theme = theme{
	border:   lipgloss.RoundedBorder(),
	accent:   lipgloss.Color("#9DD59A"),
	accent2:  lipgloss.Color("#FFB1C8"),
	text:     lipgloss.Color("#E0E4DB"),
	dim:      lipgloss.Color("#8A9487"),
	selBg:    lipgloss.Color("#2B5B35"),
	selFg:    lipgloss.Color("#D7F5D2"),
	marker:   "  ",
	radioOn:  "◉",
	radioOff: "○",
	checkOn:  "◼",
	checkOff: "◻",
	logoColors: map[rune]lipgloss.Color{
		'G': "#7FBF7C", // cuerpo
		'L': "#C8F0C2", // brillo
		'P': "#FFB1C8", // flor
		'S': "#3A4B39", // suelo
	},
	logoEmpty: "#2C342D",
}

var pixelTheme = theme{
	border:   lipgloss.OuterHalfBlockBorder(),
	accent:   lipgloss.Color("#A6E36F"),
	accent2:  lipgloss.Color("#FF6F91"),
	text:     lipgloss.Color("#F4F0E6"),
	dim:      lipgloss.Color("#9A93B8"),
	selBg:    lipgloss.Color("#A6E36F"),
	selFg:    lipgloss.Color("#14121E"),
	marker:   "▶ ",
	radioOn:  "[■]",
	radioOff: "[ ]",
	checkOn:  "[x]",
	checkOff: "[ ]",
	logoColors: map[rune]lipgloss.Color{
		'G': "#5FBF5F",
		'L': "#A6E36F",
		'P': "#FF6F91",
		'S': "#3F3B66",
	},
	logoEmpty: "#2E2B4F",
}

// logoPixels es el cactus del encabezado, un carácter por píxel ('.' es
// vacío). Se dibuja con medios bloques: cada línea de la terminal muestra
// dos filas de píxeles, así que la cantidad de filas tiene que ser par.
var logoPixels = []string{
	"......PP.....",
	"......LG.....",
	".....GLGG....",
	".....GLGG....",
	"..G..GLGG....",
	".GLG.GLGG....",
	".GLG.GLGG..G.",
	".GLG.GLGG.GLG",
	".GLGGGLGG.GLG",
	"..GGGGLGG.GLG",
	".....GLGGGGLG",
	".....GLGGGGG.",
	".....GLGG....",
	".....GLGG....",
	"..SSSSSSSSS..",
	".SSSSSSSSSSS.",
}

func themeFor(style string) theme {
	if style == "pixel-art" {
		return pixelTheme
	}
	return m3Theme
}
