// Package hardware detecta el hardware de la máquina.
package hardware

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/Oarrrr/cactus/internal/catalog"
)

// IDs PCI de fabricante.
var vendors = map[string]catalog.GPU{
	"0x8086": catalog.GPUIntel,
	"0x1002": catalog.GPUAMD,
	"0x10de": catalog.GPUNvidia,
}

// GPUs devuelve los fabricantes de las placas de video encontradas, sin repetir.
func GPUs() []catalog.GPU {
	return gpusIn("/sys/class/drm")
}

func gpusIn(root string) []catalog.GPU {
	paths, _ := filepath.Glob(filepath.Join(root, "card[0-9]*", "device", "vendor"))
	seen := map[catalog.GPU]bool{}
	var out []catalog.GPU
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		if g, ok := vendors[strings.TrimSpace(string(b))]; ok && !seen[g] {
			seen[g] = true
			out = append(out, g)
		}
	}
	return out
}
