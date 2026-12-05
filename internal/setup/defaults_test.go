package setup

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/Ilrao/cactus/internal/plan"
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
