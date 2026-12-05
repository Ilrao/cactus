package hardware

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Oarrrr/cactus/internal/catalog"
)

func TestGPUsIn(t *testing.T) {
	root := t.TempDir()
	write := func(card, vendor string) {
		dir := filepath.Join(root, card, "device")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "vendor"), []byte(vendor+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("card0", "0x8086")
	write("card1", "0x10de")
	write("card2", "0x10de")
	write("card3", "0x1234")

	got := gpusIn(root)
	if len(got) != 2 || got[0] != catalog.GPUIntel || got[1] != catalog.GPUNvidia {
		t.Fatalf("got %v", got)
	}
}
