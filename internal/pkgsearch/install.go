package pkgsearch

import (
	"context"
	"os"
	"os/exec"

	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/plan"
	"github.com/oarpy/cactus/internal/privilege"
)

// Install instala un paquete. Los de los repos van con pkexec pacman; los
// de AUR con paru o yay usando pkexec en vez de sudo. snap-pac saca un
// snapshot antes y después.
func Install(ctx context.Context, name string, allowX11 bool) error {
	if IsX11(name) && !allowX11 {
		return i18n.Errorf("%s es de X11 y cactus es solo Wayland: no se instala (si de verdad lo querés, usá --x11)", name)
	}
	// ¿Está en los repos oficiales?
	if exec.CommandContext(ctx, "pacman", "-Si", "--", name).Run() == nil {
		return privilege.Run(ctx, "pacman", "-S", "--needed", "--", name)
	}
	helper := plan.AURHelper()
	if helper == "" {
		return i18n.Errorf("%s es de AUR y no hay paru ni yay instalados", name)
	}
	cmd := exec.CommandContext(ctx, helper, "--sudo", "pkexec", "-S", "--needed", "--", name)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}
