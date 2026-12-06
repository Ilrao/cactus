package desktop

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"

	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/theme"
)

// Design es un fondo propio de cactus, que se dibuja con los colores de
// cada paleta.
type Design struct {
	ID    string
	Label string // en español (el JSON de la shell lo lleva así); se muestra con i18n.T
	draw  func(img *image.RGBA, r theme.Roles)
}

// Designs son los fondos incluidos.
var Designs = []Design{
	{ID: "formas", Label: i18n.M("Formas"), draw: drawShapes},
	{ID: "desierto", Label: i18n.M("Desierto pixel"), draw: drawDesert},
}

// WallpaperSize es el tamaño de los fondos generados (4K: se ven bien en
// cualquier monitor).
var WallpaperSize = image.Pt(3840, 2160)

// Generate dibuja un fondo y lo guarda como PNG.
func Generate(d Design, r theme.Roles, path string) error {
	img := image.NewRGBA(image.Rectangle{Max: WallpaperSize})
	d.draw(img, r)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path + ".tmp")
	if err != nil {
		return err
	}
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

func rgba(hex string) color.RGBA {
	c, err := theme.ParseHex(hex)
	if err != nil {
		return color.RGBA{A: 255}
	}
	return color.RGBA{uint8(c.R * 255), uint8(c.G * 255), uint8(c.B * 255), 255}
}

func fill(img *image.RGBA, c color.RGBA) {
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, 255
	}
}

// blend pinta un pixel mezclando con lo que había (a de 0 a 1).
func blend(img *image.RGBA, x, y int, c color.RGBA, a float64) {
	if a <= 0 || !(image.Point{x, y}.In(img.Rect)) {
		return
	}
	if a > 1 {
		a = 1
	}
	i := img.PixOffset(x, y)
	p := img.Pix[i : i+3 : i+3]
	p[0] = uint8(float64(p[0])*(1-a) + float64(c.R)*a)
	p[1] = uint8(float64(p[1])*(1-a) + float64(c.G)*a)
	p[2] = uint8(float64(p[2])*(1-a) + float64(c.B)*a)
}

// blob dibuja una forma orgánica: un círculo cuyo radio ondula según el
// ángulo, con el borde suavizado.
func blob(img *image.RGBA, cx, cy, r float64, waves [][3]float64, c color.RGBA) {
	maxR := r * 1.4
	for y := int(cy - maxR); y <= int(cy+maxR); y++ {
		for x := int(cx - maxR); x <= int(cx+maxR); x++ {
			dx, dy := float64(x)-cx, float64(y)-cy
			d := math.Hypot(dx, dy)
			th := math.Atan2(dy, dx)
			edge := r
			for _, w := range waves { // amplitud, frecuencia, fase
				edge += r * w[0] * math.Sin(w[1]*th+w[2])
			}
			blend(img, x, y, c, edge-d+0.5)
		}
	}
}

// drawShapes: fondo de Material 3 Expressive, con formas grandes en los
// colores de la paleta.
func drawShapes(img *image.RGBA, r theme.Roles) {
	fill(img, rgba(r.Bg))
	w, h := float64(img.Rect.Dx()), float64(img.Rect.Dy())
	blob(img, w*0.08, h*0.95, h*0.62, [][3]float64{{0.08, 3, 0.4}, {0.05, 5, 1.3}}, rgba(r.Decor2))
	blob(img, w*0.93, h*0.08, h*0.48, [][3]float64{{0.07, 4, 2.1}, {0.04, 7, 0.2}}, rgba(r.Decor2))
	blob(img, w*0.80, h*0.82, h*0.30, [][3]float64{{0.10, 3, 1.0}, {0.03, 8, 2.5}}, rgba(r.AccentContainer))
	blob(img, w*0.30, h*0.22, h*0.12, [][3]float64{{0.12, 5, 0.7}}, rgba(r.Decor))
	// Flor del cactus: un punto con el segundo acento.
	blob(img, w*0.72, h*0.66, h*0.055, [][3]float64{{0.18, 6, 0}}, rgba(r.Accent2))
	blob(img, w*0.72, h*0.66, h*0.02, nil, rgba(r.Bg))
}

// drawDesert: paisaje de Pixel Art dibujado a 320×180 y agrandado sin
// suavizar, con dunas, cactus, luna y estrellas.
func drawDesert(img *image.RGBA, r theme.Roles) {
	const W, H = 320, 180
	small := image.NewRGBA(image.Rect(0, 0, W, H))
	fill(small, rgba(r.Bg))
	rect := func(x0, y0, x1, y1 int, c color.RGBA) {
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				if (image.Point{x, y}).In(small.Rect) {
					small.SetRGBA(x, y, c)
				}
			}
		}
	}
	// Estrellas: posiciones fijas de un generador simple, así el fondo es
	// siempre el mismo.
	seed := uint32(7)
	next := func(n int) int {
		seed = seed*1664525 + 1013904223
		return int(seed>>8) % n
	}
	// De día (paletas claras) no hay estrellas.
	bg, _ := theme.ParseHex(r.Bg)
	_, _, bgLight := bg.HSL()
	stars := 70
	if bgLight > 0.5 {
		stars = 0
	}
	for i := 0; i < stars; i++ {
		x, y := next(W), next(H*55/100)
		c := rgba(r.TextDim)
		if i%9 == 0 {
			c = rgba(r.Accent)
		}
		rect(x, y, x+1, y+1, c)
	}
	// Luna.
	for y := -10; y <= 10; y++ {
		for x := -10; x <= 10; x++ {
			if x*x+y*y <= 100 {
				rect(250+x, 34+y, 251+x, 35+y, rgba(r.Accent2))
			}
		}
	}
	// Dunas: tres franjas onduladas.
	dune := func(base, amp float64, freq, phase float64, c color.RGBA) {
		for x := 0; x < W; x++ {
			top := int(base + amp*math.Sin(float64(x)*freq+phase))
			rect(x, top, x+1, H, c)
		}
	}
	dune(118, 6, 0.035, 1.2, rgba(r.Decor))
	dune(134, 5, 0.05, 0.3, rgba(r.Decor2))
	dune(152, 3, 0.07, 2.0, rgba(r.Surface))
	// Cactus (saguaros): tronco y dos brazos.
	cactus := func(x, base, height int, c, shade color.RGBA) {
		rect(x, base-height, x+6, base, c)
		rect(x+4, base-height, x+6, base, shade)
		rect(x-6, base-height*55/100, x, base-height*55/100+4, c)
		rect(x-6, base-height*85/100, x-2, base-height*55/100+4, c)
		rect(x+6, base-height*45/100, x+12, base-height*45/100+4, c)
		rect(x+8, base-height*75/100, x+12, base-height*45/100+4, c)
		rect(x+10, base-height*75/100, x+12, base-height*45/100+4, shade)
	}
	cactus(58, 142, 58, rgba(r.Accent), rgba(r.AccentContainer))
	cactus(214, 152, 40, rgba(r.Accent), rgba(r.AccentContainer))
	cactus(276, 132, 24, rgba(r.AccentContainer), rgba(r.Decor2))
	// Flor arriba del cactus grande.
	rect(59, 82, 65, 84, rgba(r.Accent2))

	// Agrandar sin suavizar.
	sx, sy := float64(W)/float64(img.Rect.Dx()), float64(H)/float64(img.Rect.Dy())
	for y := 0; y < img.Rect.Dy(); y++ {
		for x := 0; x < img.Rect.Dx(); x++ {
			img.SetRGBA(x, y, small.RGBAAt(int(float64(x)*sx), int(float64(y)*sy)))
		}
	}
}
