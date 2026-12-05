package setup

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Oarrrr/cactus/internal/plan"
)

func TestDefaultAppsSki(t *testing.T) {
	e, _ := testEnv(t, plan.Selection{"files": {"ski"}})
	mime := filepath.Join(e.ConfigDir, "mimeapps.list")
	write(t, mime, "[Added Associations]\ntext/plain=nvim.desktop;\n\n[Default Applications]\ninode/directory=org.gnome.Nautilus.desktop\ntext/html=zen.desktop\n")
	if _, err := defaultAppsStep(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	want := "[Added Associations]\ntext/plain=nvim.desktop;\n\n[Default Applications]\ninode/directory=ski.desktop\ntext/html=zen.desktop\n"
	if got := read(t, mime); got != want {
		t.Fatalf("mimeapps.list:\n%s", got)
	}
	portals := filepath.Join(e.ConfigDir, "xdg-desktop-portal", "niri-portals.conf")
	if got := read(t, portals); got != portalsConf {
		t.Fatalf("portales:\n%s", got)
	}

	// Si después se elige otro gestor, el de cactus se borra y vuelven los de Niri.
	e.Sel = plan.Selection{"files": {"nautilus"}}
	if _, err := defaultAppsStep(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(portals); err == nil {
		t.Fatal("la configuración de portales de cactus tenía que borrarse")
	}
	if got := read(t, mime); got != "[Added Associations]\ntext/plain=nvim.desktop;\n\n[Default Applications]\ninode/directory=org.gnome.Nautilus.desktop\ntext/html=zen.desktop\n" {
		t.Fatalf("%s", got)
	}
}

func TestDefaultAppsKeepsUserPortals(t *testing.T) {
	e, _ := testEnv(t, plan.Selection{"files": {"yazi"}})
	portals := filepath.Join(e.ConfigDir, "xdg-desktop-portal", "niri-portals.conf")
	write(t, portals, "[preferred]\ndefault=kde;\n")
	mime := filepath.Join(e.ConfigDir, "mimeapps.list")
	if _, err := defaultAppsStep(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	if read(t, portals) != "[preferred]\ndefault=kde;\n" {
		t.Fatal("la configuración propia del usuario no se toca")
	}
	if _, err := os.Stat(mime); err == nil {
		t.Fatal("Yazi corre en la terminal: no se pone como predeterminado")
	}
}

func TestSetMimeDefaultNewFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mimeapps.list")
	if changed, err := setMimeDefault(path, "inode/directory", "ski.desktop"); err != nil || !changed {
		t.Fatal(changed, err)
	}
	if got := read(t, path); got != "[Default Applications]\ninode/directory=ski.desktop\n" {
		t.Fatalf("%q", got)
	}
	if changed, _ := setMimeDefault(path, "inode/directory", "ski.desktop"); changed {
		t.Fatal("sin cambios no reescribe")
	}
}

// "Mostrar en carpeta" con Ski va en el usuario (el paquete no lo trae: choca
// con el de otros gestores). Si se elige otro gestor, se borra; uno propio
// del usuario no se toca.
func TestDefaultAppsSkiFileManager(t *testing.T) {
	e, _ := testEnv(t, plan.Selection{"files": {"ski"}})
	service := filepath.Join(e.DataDir, "dbus-1", "services", "org.freedesktop.FileManager1.service")
	if _, err := defaultAppsStep(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	if got := read(t, service); got != skiFileManager {
		t.Fatalf("servicio:\n%s", got)
	}

	e.Sel = plan.Selection{"files": {"thunar"}}
	if _, err := defaultAppsStep(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(service); err == nil {
		t.Fatal("el servicio de Ski tenía que borrarse")
	}

	own := "[D-BUS Service]\nName=org.freedesktop.FileManager1\nExec=/usr/bin/nemo\n"
	write(t, service, own)
	if _, err := defaultAppsStep(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	if got := read(t, service); got != own {
		t.Fatal("no se toca un servicio que no es de cactus")
	}
}

// El PKGBUILD de Ski no instala org.freedesktop.FileManager1.service en el
// sistema: pacman no deja instalarlo si otro gestor ya lo trae.
func TestSkiPackageSkipsFileManagerService(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "packaging", "ski-bin", "PKGBUILD"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `rm "${pkgdir}/usr/share/dbus-1/services/org.freedesktop.FileManager1.service"`) {
		t.Fatal("el PKGBUILD tiene que sacar el servicio FileManager1")
	}
}
