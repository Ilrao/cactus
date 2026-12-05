package fresh

import (
	"os"
	"strings"
	"testing"

	"github.com/Oarrrr/cactus/internal/plan"
	"github.com/Oarrrr/cactus/internal/system"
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

func TestContinueUsesSameBranch(t *testing.T) {
	t.Setenv("CACTUS_REF", "")
	post, err := postInstall("ana", plan.Defaults())
	if err != nil || !strings.Contains(post[0], "cactus/main/install.sh | CACTUS_REF='main' bash") {
		t.Fatalf("%v\n%s", err, post[0])
	}
	t.Setenv("CACTUS_REF", "pruebas/vm")
	post, _ = postInstall("ana", plan.Defaults())
	if !strings.Contains(post[0], "cactus/pruebas/vm/install.sh | CACTUS_REF='pruebas/vm' bash") {
		t.Fatalf("%s", post[0])
	}
}

func TestFirstNiriStartOpensContinue(t *testing.T) {
	sel := plan.Defaults()
	sel["terminal"] = []string{"ghostty"}
	post, _ := postInstall("ana", sel)
	if !strings.Contains(post[0], `spawn-at-startup "sh" "-c" "test -x $HOME/.local/bin/cactus || exec ghostty -e cactus-continue"`) ||
		!strings.Contains(post[0], "/home/ana/.config/niri/config.kdl") {
		t.Fatalf("%s", post[0])
	}
	sel["terminal"] = []string{"foot"}
	if post, _ := postInstall("ana", sel); !strings.Contains(post[0], "exec foot cactus-continue") {
		t.Fatalf("%s", post[0])
	}
}

func TestArchinstallSkipsWKDWait(t *testing.T) {
	args := strings.Join(Args("/tmp/c.json", "/tmp/k.json"), " ")
	if args != "--config /tmp/c.json --creds /tmp/k.json --silent --skip-wkd" {
		t.Fatal(args)
	}
}
