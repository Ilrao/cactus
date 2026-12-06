package theme

import "github.com/oarpy/cactus/internal/i18n"

// Roles son los colores de cactushell (los mismos nombres que usa Theme.qml).
type Roles struct {
	Bg                string `json:"bg"`
	Surface           string `json:"surface"`
	SurfaceHigh       string `json:"surfaceHigh"`
	SurfaceHighest    string `json:"surfaceHighest"`
	Text              string `json:"text"`
	TextDim           string `json:"textDim"`
	Accent            string `json:"accent"`
	OnAccent          string `json:"onAccent"`
	AccentContainer   string `json:"accentContainer"`
	OnAccentContainer string `json:"onAccentContainer"`
	Accent2           string `json:"accent2"`
	Outline           string `json:"outline"`
	Shadow            string `json:"shadow"`
	// Decor y Decor2 son las formas del fondo (pantalla de bloqueo, fondos).
	Decor  string `json:"decor"`
	Decor2 string `json:"decor2"`
}

// Palette son los colores de un tema: los de la shell y los de la
// terminal, en hex con "#".
type Palette struct {
	Name  string `json:"name"`
	Label string `json:"label"` // en español (marcada con i18n.M): la shell la traduce sola; en texto, i18n.T
	Light bool   `json:"light"`
	Shell Roles  `json:"shell"`

	Background string `json:"background"`
	Foreground string `json:"foreground"`
	Cursor     string `json:"cursor"`
	Selection  string `json:"selection"`
	// ANSI son los 16 colores de terminal: 0-7 normales y 8-15 brillantes
	// (negro, rojo, verde, amarillo, azul, magenta, cian, blanco).
	ANSI [16]string `json:"ansi"`
}

// FromWallpaper es el nombre de la paleta que sale de los colores del fondo.
const FromWallpaper = "fondo"

// Order es el orden en que se muestran las paletas.
var Order = []string{"cactus-noche", "desierto", "flor-de-tuna", "oasis", "cactus-pixel", "cactus-dia", "papel"}

// Palettes son las paletas incluidas.
var Palettes = map[string]Palette{
	"cactus-noche": {
		Name: "cactus-noche", Label: i18n.M("Cactus noche"),
		Shell: Roles{
			Bg: "#0F1510", Surface: "#1B211B", SurfaceHigh: "#252B24", SurfaceHighest: "#30362F",
			Text: "#E0E4DB", TextDim: "#B5BEB1", Accent: "#9DD59A", OnAccent: "#0A3817",
			AccentContainer: "#2B5B35", OnAccentContainer: "#B8F0B3", Accent2: "#FFB1C8",
			Outline: "#4A5547", Shadow: "#000000", Decor: "#16211A", Decor2: "#1A261D",
		},
		Background: "#0F1510", Foreground: "#E0E4DB", Cursor: "#9DD59A", Selection: "#2B5B35",
		ANSI: [16]string{
			"#1B211B", "#FFB4AB", "#9DD59A", "#E6C97A", "#9CC9E8", "#FFB1C8", "#A0D6C8", "#C0C9BC",
			"#4A5547", "#FFDAD6", "#B8F0B3", "#F5E1A4", "#C3E3F7", "#FFD8E4", "#C4F0E4", "#E0E4DB",
		},
	},
	"cactus-pixel": {
		Name: "cactus-pixel", Label: i18n.M("Cactus pixel"),
		Shell: Roles{
			Bg: "#1F1D36", Surface: "#2E2B4F", SurfaceHigh: "#3F3B66", SurfaceHighest: "#4A4577",
			Text: "#F4F0E6", TextDim: "#B8B0D0", Accent: "#A6E36F", OnAccent: "#14121E",
			AccentContainer: "#3F3B66", OnAccentContainer: "#A6E36F", Accent2: "#FF6F91",
			Outline: "#14121E", Shadow: "#0C0B14", Decor: "#2A2547", Decor2: "#332D57",
		},
		Background: "#1F1D36", Foreground: "#F4F0E6", Cursor: "#A6E36F", Selection: "#3F3B66",
		ANSI: [16]string{
			"#14121E", "#E8505B", "#5FBF5F", "#FFB347", "#6FA8FF", "#FF6F91", "#73EFF7", "#B8B0D0",
			"#566C86", "#FF8C94", "#A6E36F", "#F2D398", "#9CC4FF", "#FFA3B8", "#A8F5FA", "#F4F0E6",
		},
	},
	"desierto":     derive("desierto", i18n.M("Desierto"), "#2A1F1A", "#F2C48D", "#E9A3A0", "#7A4E2D"),
	"flor-de-tuna": derive("flor-de-tuna", i18n.M("Flor de tuna"), "#2A1520", "#FFB1C8", "#F6D26B", "#7D2950"),
	"oasis":        derive("oasis", i18n.M("Oasis"), "#121D22", "#8FD3E8", "#C7E89A", "#1D5566"),
	"cactus-dia": {
		Name: "cactus-dia", Label: i18n.M("Cactus día"), Light: true,
		Shell: Roles{
			Bg: "#F6FBF1", Surface: "#EAF1E4", SurfaceHigh: "#E1EADB", SurfaceHighest: "#D6E1CF",
			Text: "#181D17", TextDim: "#424940", Accent: "#3B6939", OnAccent: "#FFFFFF",
			AccentContainer: "#BCF0B4", OnAccentContainer: "#002204", Accent2: "#9C4462",
			Outline: "#9AA596", Shadow: "#3C4A3A", Decor: "#E4EEDD", Decor2: "#DAE7D2",
		},
		Background: "#F6FBF1", Foreground: "#181D17", Cursor: "#3B6939", Selection: "#BCF0B4",
		ANSI: [16]string{
			"#181D17", "#BA1A1A", "#3B6939", "#7A5900", "#2F5F87", "#9C4462", "#1E6B5F", "#D6E1CF",
			"#424940", "#D93A3A", "#4E8A4B", "#9C7400", "#3F78A8", "#B85B7A", "#2B8A7B", "#EAF1E4",
		},
	},
	// Papel: clara, para el neobrutalismo. Fondo crema, negro como acento
	// (con letras lima), lima en los contenedores y rosa como segundo acento.
	"papel": {
		Name: "papel", Label: i18n.M("Papel"), Light: true,
		Shell: Roles{
			Bg: "#FFF1D6", Surface: "#FFFFFF", SurfaceHigh: "#FFF8EA", SurfaceHighest: "#F3E3C3",
			Text: "#111111", TextDim: "#4A4236", Accent: "#111111", OnAccent: "#B9F26A",
			AccentContainer: "#B9F26A", OnAccentContainer: "#111111", Accent2: "#FF6F9C",
			Outline: "#111111", Shadow: "#111111", Decor: "#FFE7A8", Decor2: "#FFD9E5",
		},
		Background: "#FFF8EA", Foreground: "#111111", Cursor: "#111111", Selection: "#B9F26A",
		ANSI: [16]string{
			"#111111", "#C42B2B", "#2E7D1F", "#8A6400", "#1F5FA8", "#B0306A", "#1F7A70", "#E9DCC0",
			"#4A4236", "#E04848", "#3E9A2A", "#A67A00", "#2F78C4", "#CC4785", "#2A9488", "#FFF8EA",
		},
	},
}

// derive arma una paleta oscura a partir del fondo, el acento, el segundo
// acento y el contenedor del acento; el resto sale del tono del acento.
func derive(name, label, bg, accent, accent2, container string) Palette {
	p := darkFrom(mustHex(accent))
	p.Name, p.Label = name, label
	p.Shell.Bg, p.Shell.Accent, p.Shell.Accent2, p.Shell.AccentContainer = bg, accent, accent2, container
	p.Background, p.Cursor, p.Selection = bg, accent, container
	// Superficies y formas: el fondo apenas más claro.
	b := mustHex(bg)
	h, s, l := b.HSL()
	p.Shell.Surface = HSL(h, s*0.8, l+0.04).Hex()
	p.Shell.SurfaceHigh = HSL(h, s*0.7, l+0.08).Hex()
	p.Shell.SurfaceHighest = HSL(h, s*0.6, l+0.13).Hex()
	p.Shell.Decor = HSL(h, s, l+0.025).Hex()
	p.Shell.Decor2 = HSL(h, s, l+0.05).Hex()
	p.ANSI[0] = p.Shell.Surface
	return p
}

// darkFrom genera una paleta oscura completa a partir de un color semilla.
func darkFrom(seed RGB) Palette {
	h, s, _ := seed.HSL()
	sat := func(v float64) float64 { return s * v / 0.6 }
	if s < 0.08 { // gris: se deja casi sin color
		sat = func(v float64) float64 { return 0.04 }
	}
	r := Roles{
		Bg:                HSL(h, sat(0.25), 0.07).Hex(),
		Surface:           HSL(h, sat(0.18), 0.11).Hex(),
		SurfaceHigh:       HSL(h, sat(0.15), 0.15).Hex(),
		SurfaceHighest:    HSL(h, sat(0.13), 0.20).Hex(),
		Text:              HSL(h, sat(0.15), 0.88).Hex(),
		TextDim:           HSL(h, sat(0.10), 0.73).Hex(),
		Accent:            HSL(h, clamp01(sat(0.5)), 0.74).Hex(),
		OnAccent:          HSL(h, clamp01(sat(0.7)), 0.14).Hex(),
		AccentContainer:   HSL(h, clamp01(sat(0.4)), 0.27).Hex(),
		OnAccentContainer: HSL(h, clamp01(sat(0.6)), 0.86).Hex(),
		Accent2:           HSL(h+60, clamp01(sat(0.7)), 0.80).Hex(),
		Outline:           HSL(h, sat(0.08), 0.31).Hex(),
		Shadow:            "#000000",
		Decor:             HSL(h, sat(0.25), 0.10).Hex(),
		Decor2:            HSL(h, sat(0.25), 0.13).Hex(),
	}
	p := Palette{Shell: r, Background: r.Bg, Foreground: r.Text, Cursor: r.Accent, Selection: r.AccentContainer}
	hues := []float64{0, 4, 120, 45, 205, 330, 170}
	for i := 1; i <= 6; i++ {
		p.ANSI[i] = HSL(hues[i], 0.6, 0.74).Hex()
		p.ANSI[i+8] = HSL(hues[i], 0.65, 0.84).Hex()
	}
	p.ANSI[1], p.ANSI[9] = HSL(4, 0.85, 0.80).Hex(), HSL(4, 0.9, 0.88).Hex()
	p.ANSI[0], p.ANSI[8] = r.Surface, r.Outline
	p.ANSI[7], p.ANSI[15] = r.TextDim, r.Text
	return p
}

func clamp01(v float64) float64 {
	if v > 1 {
		return 1
	}
	return v
}

// FromColor genera la paleta "Del fondo" a partir del color dominante.
func FromColor(seed RGB) Palette {
	p := darkFrom(seed)
	p.Name, p.Label = FromWallpaper, i18n.M("Del fondo")
	return p
}

// DefaultPalette devuelve la paleta que va con cada estilo.
func DefaultPalette(s Style) Palette {
	switch s {
	case PixelArt:
		return Palettes["cactus-pixel"]
	case NeoBrutalism:
		return Palettes["papel"]
	}
	return Palettes["cactus-noche"]
}
