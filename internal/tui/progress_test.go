package tui

import (
	"errors"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/Oarrrr/cactus/internal/progress"
)

func TestClean(t *testing.T) {
	in := "\x1b[1;31marchinstall\x1b[0m falló\t(1/2)\x1b]0;título\x07\r"
	if got := clean(in); got != "archinstall falló    (1/2)" {
		t.Fatalf("%q", got)
	}
}

// La pantalla siempre entra en la terminal, aun con un error largo y
// líneas con colores.
func TestProgressFits(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	log := []string{
		"archinstall.lib.exceptions.SysCallError: ['/usr/bin/arch-chroot', '-S', '/mnt', 'bash', '/var/tmp/user-command.0.sh'] exited with abnormal exit code [1]: \x1b[31mmount: /.snapshots: can't find in /etc/fstab.\x1b[0m",
		" libblockdev-swap...  9.1 KiB  22.6 KiB/s 00:00 [----------------------] 100%",
		"Press ^] three times within 1s to disconnect TTY.",
		"mount: /.snapshots: can't find in /etc/fstab.",
	}
	for _, size := range [][2]int{{80, 24}, {100, 30}, {160, 50}, {60, 18}} {
		for _, failed := range []bool{false, true} {
			tr := progress.Fresh()
			tr.Feed(progress.Marker + " phase archinstall")
			tr.Feed("Executing custom command \"set -e\" ...")
			m := NewProgress("m3-expressive", "Instalando Arch Linux", "/root/.local/state/cactus/install.log", tr, nil, nil)
			m.width, m.height, m.showLog = size[0], size[1], !failed
			for _, l := range log {
				m.log = append(m.log, clean(l))
			}
			if failed {
				m.finished, m.err = true, errors.New("archinstall falló: exit status 1 (más detalle en /var/log/archinstall/install.log)")
			}
			v := m.View()
			if h := lipgloss.Height(v); h > size[1] {
				t.Errorf("%dx%d (error %v): %d líneas", size[0], size[1], failed, h)
			}
			for _, l := range strings.Split(v, "\n") {
				if lw := lipgloss.Width(l); lw > size[0] {
					t.Errorf("%dx%d (error %v): línea de %d columnas", size[0], size[1], failed, lw)
					break
				}
			}
			if failed && !strings.Contains(v, "can't find in /etc/fstab") {
				t.Errorf("%dx%d: el motivo del error tiene que verse", size[0], size[1])
			}
		}
	}
}
