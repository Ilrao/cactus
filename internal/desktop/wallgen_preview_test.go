package desktop

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Oarrrr/cactus/internal/theme"
)

// Genera todos los fondos en CACTUS_WALLS para mirarlos (no corre en CI).
func TestGenerateAllForPreview(t *testing.T) {
	dir := os.Getenv("CACTUS_WALLS")
	if dir == "" {
		t.Skip("CACTUS_WALLS sin definir")
	}
	for _, name := range theme.Order {
		for _, d := range Designs {
			if err := Generate(d, theme.Palettes[name].Shell, filepath.Join(dir, d.ID+"-"+name+".png")); err != nil {
				t.Fatal(err)
			}
		}
	}
}
