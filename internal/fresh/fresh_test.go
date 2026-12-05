package fresh

import (
	"os"
	"strings"
	"testing"

	"github.com/Ilrao/cactus/internal/plan"
	"github.com/Ilrao/cactus/internal/system"
)

func TestInputAndFiles(t *testing.T) {
	sel := plan.Defaults()
	sel["disk"] = []string{"/dev/vda"}
	sel["keyboard"] = []string{"latam"}
	sel["language"] = []string{"es_AR"}
	sel["timezone"] = []string{"America/Argentina/Buenos_Aires"}
	sel["hostname"] = []string{"cactus"}
	sel["username"] = []string{"ana"}
	disks := []system.Disk{{Path: "/dev/vda", SizeBytes: 64e9, SectorSize: 512}}

	in, err := Input(sel, "secreta123", plan.Plan{Repo: []string{"niri"}}, disks, "")
	if err != nil {
		t.Fatal(err)
	}
	if in.Keyboard.Console != "la-latin1" || in.Username != "ana" || len(in.PostInstall) != 1 {
		t.Fatalf("got %+v", in)
	}
	if !strings.Contains(in.PostInstall[0], "/home/ana/.config/cactus/selection.json") || strings.Contains(in.PostInstall[0], "secreta123") {
		t.Fatal("el script posterior tiene que guardar la selección y nunca la contraseña")
	}

	cfg, creds, cleanup, err := Files(in)
	if err != nil {
		t.Fatal(err)
	}
	st, _ := os.Stat(creds)
	if st.Mode().Perm() != 0o600 {
		t.Fatalf("permisos de las credenciales: %v", st.Mode().Perm())
	}
	cleanup()
	if _, err := os.Stat(cfg); !os.IsNotExist(err) {
		t.Fatal("cleanup tiene que borrar los archivos")
	}
}

func TestInputUnknownDisk(t *testing.T) {
	sel := plan.Defaults()
	sel["disk"] = []string{"/dev/sdz"}
	if _, err := Input(sel, "x", plan.Plan{}, nil, ""); err == nil {
		t.Fatal("debería fallar con un disco que no existe")
	}
}

func TestInputAddsRootScript(t *testing.T) {
	sel := plan.Defaults()
	sel["disk"] = []string{"/dev/vda"}
	sel["keyboard"] = []string{"us"}
	sel["username"] = []string{"ana"}
	disks := []system.Disk{{Path: "/dev/vda", SizeBytes: 64e9}}
	in, err := Input(sel, "secreta123", plan.Plan{}, disks, "systemctl enable --force greetd.service")
	if err != nil {
		t.Fatal(err)
	}
	if len(in.PostInstall) != 2 || !strings.Contains(in.PostInstall[1], "greetd") {
		t.Fatalf("post: %v", in.PostInstall)
	}
}
