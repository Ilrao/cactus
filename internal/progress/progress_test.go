package progress

import (
	"fmt"
	"strings"
	"testing"
)

func feed(t *testing.T, tr *Tracker, text string) {
	t.Helper()
	for _, l := range strings.Split(text, "\n") {
		tr.Feed(l)
	}
}

// Salida de pacman sin terminal (como la ve cactus).
const pacmanOut = `resolving dependencies...
looking for conflicting packages...

Packages (4) niri-26.04-1  quickshell-0.3.2-1  tmux-3.5-1  zsh-5.9-5

Total Download Size:   12.00 MiB
:: Proceed with installation? [Y/n]
:: Retrieving packages...
 niri-26.04-1-x86_64 downloading...
 quickshell-0.3.2-1-x86_64 downloading...
 tmux-3.5-1-x86_64 downloading...
 zsh-5.9-5-x86_64 downloading...
(4/4) checking keys in keyring
(4/4) checking package integrity
(1/4) installing niri
(2/4) installing quickshell
(3/4) installing tmux
(4/4) installing zsh
:: Running post-transaction hooks...
(1/2) Arming ConditionNeedsUpdate...`

func TestExistingInstall(t *testing.T) {
	tr := Existing(4, 1, 1, 10)
	if tr.Percent() != 0 {
		t.Fatal(tr.Percent())
	}
	if !tr.Feed("antes de empezar") {
		t.Fatal("las líneas comunes se muestran")
	}
	if tr.Feed(Marker + " phase aur") {
		t.Fatal("los avisos de cactus no se muestran")
	}
	feed(t, tr, Marker+" steps 2\n"+Marker+" step Compilando zen-browser-bin")
	feed(t, tr, "==> Making package: zen-browser-bin 1.0-1\n==> Finished making: zen-browser-bin 1.0-1\n"+Marker+" step-done")
	if tr.Label() != "Compilando zen-browser-bin" {
		t.Fatalf("etiqueta: %q", tr.Label())
	}
	// AUR pesa 0.25 de 1.0: con 1 de 2 compilado, 12,5 %.
	if p := tr.Percent(); p < 12 || p > 13 {
		t.Fatalf("a mitad de AUR: %.1f", p)
	}
	feed(t, tr, Marker+" step Compilando ski-bin\n"+Marker+" step-done")

	tr.Feed(Marker + " phase repo")
	last := 0.0
	for _, l := range strings.Split(pacmanOut, "\n") {
		tr.Feed(l)
		if p := tr.Percent(); p < last {
			t.Fatalf("bajó de %.1f a %.1f en %q", last, p, l)
		} else {
			last = p
		}
		if strings.Contains(l, "(2/4) installing quickshell") && tr.Label() != "Instalando quickshell" {
			t.Fatalf("etiqueta: %q", tr.Label())
		}
	}
	// AUR y repos: 0.25 + 0.55.
	if p := tr.Percent(); p < 79.9 || p > 80.1 {
		t.Fatalf("después de pacman: %.1f", p)
	}

	feed(t, tr, Marker+" phase root\n"+Marker+" phase setup\n"+Marker+" steps 10")
	for i := 0; i < 5; i++ {
		feed(t, tr, fmt.Sprintf("%s step Paso %d\n%s step-done", Marker, i, Marker))
	}
	if tr.Label() != "Paso 4" {
		t.Fatalf("etiqueta: %q", tr.Label())
	}
	if p := tr.Percent(); p < 92 || p > 93 {
		t.Fatalf("a mitad de la configuración: %.1f", p)
	}
	tr.Feed(Marker + " done")
	if !tr.Done() || tr.Percent() != 100 {
		t.Fatal("tendría que estar en 100")
	}
}

func TestWithoutAUR(t *testing.T) {
	tr := Existing(4, 0, 0, 2)
	feed(t, tr, Marker+" phase repo\n"+pacmanOut)
	// Sin AUR, repo pesa 0.55 de 0.75.
	if p := tr.Percent(); p < 73 || p > 74 {
		t.Fatalf("%.1f", p)
	}
}

func TestFresh(t *testing.T) {
	tr := Fresh()
	out := `Fetching Arch Linux package database...
Starting device modifications in
Wiping partitions and metadata: /dev/nvme0n1
Creating partitions: /dev/nvme0n1
Creating subvolumes: /dev/nvme0n1p2
Starting installation...
Installing packages: ['base', 'base-devel', 'linux', 'linux-firmware']
Packages (2) base-3-2  linux-6.17-1
 base-3-2-any downloading...
 linux-6.17-1-x86_64 downloading...
(1/2) installing base
(2/2) installing linux
Installing packages: ['niri', 'ghostty', 'quickshell', 'tmux', 'zsh', 'nautilus', 'neovim', 'snapper', 'snap-pac', 'bluez']
Packages (40) niri-26.04-1
(20/40) installing ghostty
(40/40) installing bluez
Adding bootloader Systemd-boot to /dev/nvme0n1p1
Creating user ana
Executing custom command "set -e ..." ...
Installation completed without any errors.`
	tr.Feed(Marker + " phase archinstall")
	last := 0.0
	for _, l := range strings.Split(out, "\n") {
		tr.Feed(l)
		p := tr.Percent()
		if p < last {
			t.Fatalf("bajó en %q: %.1f → %.1f", l, last, p)
		}
		last = p
		switch {
		// archinstall es el 60 % de la barra; el resto, cactus finish.
		case strings.HasPrefix(l, "Creating partitions") && (p < 2.39 || p > 2.41 || tr.Label() != "Creando las particiones"):
			t.Fatalf("%q: %.1f %q", l, p, tr.Label())
		case l == "(2/2) installing linux" && (p < 17.9 || p > 18.1):
			t.Fatalf("base instalada: %.1f", p)
		case l == "(20/40) installing ghostty" && (p < 21 || p > 36):
			t.Fatalf("a mitad de los paquetes: %.1f", p)
		}
	}
	if tr.Done() || tr.Percent() < 59.9 || tr.Percent() > 60.1 {
		t.Fatalf("archinstall solo llega al 60 %%: %.1f, terminado %v", tr.Percent(), tr.Done())
	}
	// cactus finish, dentro del sistema nuevo.
	for _, l := range []string{Marker + " phase aur", Marker + " steps 1", Marker + " step Compilando zen-browser-bin", Marker + " step-done", Marker + " phase repo", Marker + " phase root", Marker + " phase setup"} {
		tr.Feed(l)
		if p := tr.Percent(); p < last {
			t.Fatalf("bajó en %q: %.1f → %.1f", l, last, p)
		} else {
			last = p
		}
	}
	if last < 84 || last > 86 {
		t.Fatalf("antes de configurar el usuario: %.1f", last)
	}
	tr.Feed(Marker + " done")
	if !tr.Done() || tr.Percent() != 100 {
		t.Fatal("no terminó")
	}
}

func TestPkgName(t *testing.T) {
	for in, want := range map[string]string{"zen-browser-bin-1.2-1-x86_64": "zen-browser-bin", "niri-26.04-1-x86_64": "niri", "raro": "raro"} {
		if got := pkgName(in); got != want {
			t.Errorf("%s: %s", in, got)
		}
	}
}
