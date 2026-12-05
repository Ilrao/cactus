package desktop

import (
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Oarrrr/cactus/internal/theme"
)

func TestBuiltinWallpapers(t *testing.T) {
	WallpaperSize = image.Pt(64, 36)
	t.Setenv("WAYLAND_DISPLAY", "")
	dir := t.TempDir()
	w := Wallpapers{
		Dir:        filepath.Join(dir, "Pictures"),
		BuiltinDir: filepath.Join(dir, "builtin"),
		State:      filepath.Join(dir, "state"),
	}
	os.MkdirAll(w.Dir, 0o755)
	os.WriteFile(filepath.Join(w.Dir, "playa.jpg"), []byte("x"), 0o644)

	noche := theme.Palettes["cactus-noche"]
	items, err := w.Items(noche)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 || !items[0].Builtin || items[0].Name != "Formas" || items[2].Name != "playa" || items[2].Builtin {
		t.Fatalf("%+v", items)
	}
	if _, err := os.Stat(items[1].Path); err != nil {
		t.Fatal("el fondo propio tiene que generarse")
	}

	// Un fondo propio sigue a la paleta; uno del usuario no.
	w.Choose(items[1].Path)
	oasis := theme.Palettes["oasis"]
	if changed, err := w.FollowPalette(oasis); err != nil || !changed || !strings.HasSuffix(w.Current(), "cactus-desierto-oasis.png") {
		t.Fatalf("%v %v %s", changed, err, w.Current())
	}
	w.Choose(items[2].Path)
	if changed, _ := w.FollowPalette(noche); changed || w.Current() != items[2].Path {
		t.Fatal("el fondo del usuario no se toca")
	}
	marked, _ := w.Items(noche)
	if !marked[2].Current || marked[0].Current {
		t.Fatalf("actual: %+v", marked)
	}

	// La paleta "Del fondo" lleva su acento en el nombre del archivo.
	fondo := theme.FromColor(theme.HSL(20, 0.7, 0.5))
	if !strings.Contains(w.BuiltinPath(Designs[0], fondo), "fondo-") {
		t.Fatal(w.BuiltinPath(Designs[0], fondo))
	}
}
