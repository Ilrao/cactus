// Package packaging guarda los PKGBUILD de cactus para programas que
// todavía no están en los repos ni en AUR. El instalador los compila con
// makepkg e instala el resultado con pacman, así quedan registrados como
// cualquier paquete.
package packaging

import "embed"

// Files tiene una carpeta por paquete, con su PKGBUILD.
//
//go:embed */PKGBUILD
var Files embed.FS

// PKGBUILD devuelve el PKGBUILD de un paquete.
func PKGBUILD(name string) ([]byte, error) {
	return Files.ReadFile(name + "/PKGBUILD")
}
