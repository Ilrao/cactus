// Package theme modela los temas de cactushell.
//
// Un tema es una paleta (colores) más un estilo (formas, tipografía,
// iconos y animaciones). Los estilos y paletas viven en themes/ como TOML.
package theme

// Style identifica un estilo visual.
type Style string

const (
	MaterialExpressive Style = "m3-expressive"
	PixelArt           Style = "pixel-art"
	// Bento: todo en tiles de distintos tamaños, esquinas muy redondeadas.
	Bento Style = "bento"
	// NeoBrutalism: bordes negros gruesos, colores planos y sombras duras.
	NeoBrutalism Style = "neo-brutalism"
)

// Styles son los estilos disponibles hoy.
var Styles = []Style{MaterialExpressive, PixelArt, Bento, NeoBrutalism}

// Theme combina un estilo con una paleta.
type Theme struct {
	Style   Style
	Palette string // nombre de un archivo en themes/palettes
}
