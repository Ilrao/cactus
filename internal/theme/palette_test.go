package theme

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCurrent(t *testing.T) {
	p := filepath.Join(t.TempDir(), "theme.toml")
	os.WriteFile(p, []byte("# tema\nstyle = \"pixel-art\"\npalette = \"cactus-pixel\"\n"), 0o644)
	st, pal := Current(p)
	if st != PixelArt || pal.Name != "cactus-pixel" {
		t.Fatalf("got %s %s", st, pal.Name)
	}
	st, pal = Current(filepath.Join(t.TempDir(), "no-existe.toml"))
	if st != MaterialExpressive || pal.Name != "cactus-noche" {
		t.Fatalf("por defecto: %s %s", st, pal.Name)
	}
}
