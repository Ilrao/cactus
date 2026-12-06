// Package pkg abstrae el gestor de paquetes de cada distro.
package pkg

import (
	"context"
	"os/exec"

	"github.com/oarpy/cactus/internal/distro"
	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/privilege"
)

// Manager instala y consulta paquetes.
type Manager interface {
	Name() string
	Install(ctx context.Context, pkgs ...string) error
	Installed(pkg string) bool
}

// For devuelve el gestor de paquetes que corresponde a la distro.
func For(info distro.Info) (Manager, error) {
	switch info.Family {
	case distro.FamilyArch:
		return pacman{}, nil
	default:
		return nil, i18n.Errorf("la distro %q todavía no está soportada", info.ID)
	}
}

type pacman struct{}

func (pacman) Name() string { return "pacman" }

func (pacman) Install(ctx context.Context, pkgs ...string) error {
	if len(pkgs) == 0 {
		return nil
	}
	args := append([]string{"-S", "--needed", "--noconfirm"}, pkgs...)
	return privilege.Run(ctx, "pacman", args...)
}

func (pacman) Installed(p string) bool {
	return exec.Command("pacman", "-Qq", p).Run() == nil
}
