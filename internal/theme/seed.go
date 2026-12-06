package theme

import (
	"image"
	_ "image/jpeg" // fondos en JPEG
	_ "image/png"  // y en PNG
	"math"
	"os"

	"github.com/oarpy/cactus/internal/i18n"
	_ "golang.org/x/image/webp" // y en WebP
)

// SeedFromImage busca el color dominante de una imagen: agrupa los colores
// por tono, pesando cuánto color tienen, y devuelve el promedio del grupo
// más fuerte. Una imagen casi gris devuelve un gris.
func SeedFromImage(path string) (RGB, error) {
	f, err := os.Open(path)
	if err != nil {
		return RGB{}, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return RGB{}, i18n.Errorf("no se pudo leer la imagen: %w", err)
	}
	b := img.Bounds()
	step := int(math.Max(1, math.Max(float64(b.Dx()), float64(b.Dy()))/96))

	const buckets = 24
	var weight [buckets]float64
	var sum [buckets]RGB
	var gray RGB
	n := 0.0
	for y := b.Min.Y; y < b.Max.Y; y += step {
		for x := b.Min.X; x < b.Max.X; x += step {
			r, g, bl, _ := img.At(x, y).RGBA()
			c := RGB{float64(r) / 0xffff, float64(g) / 0xffff, float64(bl) / 0xffff}
			gray.R, gray.G, gray.B = gray.R+c.R, gray.G+c.G, gray.B+c.B
			n++
			h, s, l := c.HSL()
			// Pesan los colores vivos y de luz media; los casi negros o
			// casi blancos casi no cuentan.
			w := s * (1 - math.Abs(2*l-1))
			if w < 0.05 {
				continue
			}
			i := int(h/360*buckets) % buckets
			weight[i] += w
			sum[i].R, sum[i].G, sum[i].B = sum[i].R+c.R*w, sum[i].G+c.G*w, sum[i].B+c.B*w
		}
	}
	if n == 0 {
		return RGB{}, i18n.New("imagen vacía")
	}
	best, total := 0, 0.0
	for i := range weight {
		total += weight[i]
		if weight[i] > weight[best] {
			best = i
		}
	}
	if total/n < 0.03 || weight[best] == 0 {
		return RGB{gray.R / n, gray.G / n, gray.B / n}, nil
	}
	w := weight[best]
	return RGB{sum[best].R / w, sum[best].G / w, sum[best].B / w}, nil
}
