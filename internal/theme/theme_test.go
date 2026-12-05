package theme

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// contrast es la relación de contraste de WCAG entre dos colores.
func contrast(a, b string) float64 {
	lum := func(h string) float64 {
		c := mustHex(h)
		f := func(v float64) float64 {
			if v <= 0.03928 {
				return v / 12.92
			}
			return math.Pow((v+0.055)/1.055, 2.4)
		}
		return 0.2126*f(c.R) + 0.7152*f(c.G) + 0.0722*f(c.B)
	}
	l1, l2 := lum(a), lum(b)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

func checkPalette(t *testing.T, p Palette) {
	t.Helper()
	v := reflect.ValueOf(p.Shell)
	for i := 0; i < v.NumField(); i++ {
		if _, err := ParseHex(v.Field(i).String()); err != nil {
			t.Errorf("%s: %s: %v", p.Name, v.Type().Field(i).Name, err)
		}
	}
	for i, c := range p.ANSI {
		if _, err := ParseHex(c); err != nil {
			t.Errorf("%s: ANSI %d: %v", p.Name, i, err)
		}
	}
	r := p.Shell
	pairs := []struct {
		fg, bg string
		min    float64
		what   string
	}{
		{r.Text, r.Bg, 7, "texto sobre fondo"},
		{r.Text, r.SurfaceHighest, 4.5, "texto sobre superficie"},
		{r.TextDim, r.Surface, 4.5, "texto tenue"},
		{r.OnAccent, r.Accent, 4.5, "texto sobre acento"},
		{r.OnAccentContainer, r.AccentContainer, 4.5, "texto sobre contenedor"},
		{p.Foreground, p.Background, 7, "terminal"},
	}
	for _, c := range pairs {
		if got := contrast(c.fg, c.bg); got < c.min {
			t.Errorf("%s: %s: contraste %.1f (mínimo %.1f)", p.Name, c.what, got, c.min)
		}
	}
}

func TestPalettes(t *testing.T) {
	if len(Order) != len(Palettes) {
		t.Fatal("Order y Palettes no coinciden")
	}
	for _, name := range Order {
		p, ok := Palettes[name]
		if !ok || p.Name != name || p.Label == "" {
			t.Fatalf("paleta %q", name)
		}
		checkPalette(t, p)
	}
	// Las dos de siempre no cambian de color.
	if Palettes["cactus-noche"].Shell.Accent != "#9DD59A" || Palettes["cactus-pixel"].Shell.Bg != "#1F1D36" {
		t.Fatal("cambiaron los colores de las paletas originales")
	}
}

func TestFromColor(t *testing.T) {
	for _, seed := range []string{"#E0662B", "#3355FF", "#808080", "#1A9C4A", "#F7E26B"} {
		p := FromColor(mustHex(seed))
		if p.Name != FromWallpaper {
			t.Fatal(p.Name)
		}
		checkPalette(t, p)
	}
}

func TestSeedFromImage(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 200, 100))
	for y := 0; y < 100; y++ {
		for x := 0; x < 200; x++ {
			c := color.RGBA{10, 10, 12, 255} // casi negro: no cuenta
			if x > 60 {
				c = color.RGBA{220, 110, 40, 255} // naranja
			}
			if x > 180 {
				c = color.RGBA{40, 90, 220, 255} // un poco de azul
			}
			img.Set(x, y, c)
		}
	}
	path := filepath.Join(t.TempDir(), "fondo.png")
	f, _ := os.Create(path)
	png.Encode(f, img)
	f.Close()

	seed, err := SeedFromImage(path)
	if err != nil {
		t.Fatal(err)
	}
	if h, _, _ := seed.HSL(); h < 15 || h > 35 {
		t.Fatalf("tendría que ser naranja: %s (tono %.0f)", seed.Hex(), h)
	}
	if _, err := SeedFromImage(filepath.Join(t.TempDir(), "no.png")); err == nil {
		t.Fatal("sin imagen tiene que fallar")
	}
}

func TestSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cactus", "theme.toml")
	s, ok := LoadSettings(path)
	if ok || s != DefaultSettings() {
		t.Fatalf("%+v %v", s, ok)
	}
	want := Settings{Style: PixelArt, Palette: "oasis", ApplyTerminal: true, ApplyApps: false, ApplyRGB: true}
	if err := want.Save(path); err != nil {
		t.Fatal(err)
	}
	if got, ok := LoadSettings(path); !ok || got != want {
		t.Fatalf("%+v", got)
	}
	if (Settings{Style: "barroco", Palette: "oasis"}).Valid() == nil || (Settings{Style: PixelArt, Palette: "x"}).Valid() == nil {
		t.Fatal("tendrían que ser inválidos")
	}

	// "Del fondo" se lee de palette.json; si no está, la del estilo.
	fondo := Settings{Style: PixelArt, Palette: FromWallpaper}
	if Resolve(path, fondo).Name != "cactus-pixel" {
		t.Fatal("sin palette.json va la del estilo")
	}
	gen := FromColor(mustHex("#E0662B"))
	SaveResolved(path, gen)
	if Resolve(path, fondo).Shell.Accent != gen.Shell.Accent {
		t.Fatal("tendría que leer palette.json")
	}
}
