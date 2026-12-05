package fresh

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// Arma un sistema "recién instalado" con el usuario ana y un arch-chroot
// falso que anota cómo lo llamaron y sale con code.
func fakeInstall(t *testing.T, code string) (root, log string) {
	t.Helper()
	root = t.TempDir()
	os.MkdirAll(filepath.Join(root, "etc"), 0o755)
	os.WriteFile(filepath.Join(root, "etc", "passwd"), []byte("root:x:0:0::/root:/bin/bash\nana:x:1000:1000:Ana:/home/ana:/usr/bin/zsh\n"), 0o644)
	os.MkdirAll(filepath.Join(root, "home", "ana"), 0o700)
	dir := t.TempDir()
	log = filepath.Join(dir, "log")
	script := filepath.Join(dir, "arch-chroot")
	os.WriteFile(script, []byte("#!/bin/sh\necho \"$@\" > "+log+"\nexit "+code+"\n"), 0o755)
	old := Chroot
	Chroot = script
	t.Cleanup(func() { Chroot = old })
	return root, log
}

func TestFinish(t *testing.T) {
	root, log := fakeInstall(t, "0")
	bin := filepath.Join(t.TempDir(), "cactus")
	os.WriteFile(bin, []byte("binario"), 0o755)
	checkout := t.TempDir()
	os.MkdirAll(filepath.Join(checkout, ".git"), 0o755)
	os.WriteFile(filepath.Join(checkout, "go.mod"), []byte("module x"), 0o644)

	var out bytes.Buffer
	if err := Finish(context.Background(), FinishOptions{Root: root, User: "ana", Binary: bin, Checkout: checkout}, &out); err != nil {
		t.Fatal(err, out.String())
	}
	// Entra al sistema nuevo y corre ahí el cactus copiado.
	b, _ := os.ReadFile(log)
	if got := strings.TrimSpace(string(b)); got != root+" /home/ana/.local/bin/cactus finish --user ana" {
		t.Fatalf("arch-chroot %s", got)
	}
	copied := filepath.Join(root, "home", "ana", ".local", "bin", "cactus")
	st, err := os.Stat(copied)
	if err != nil || st.Mode()&0o111 == 0 {
		t.Fatalf("el binario tiene que quedar ejecutable: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "home", "ana", ".local", "share", "cactus", "go.mod")); err != nil {
		t.Fatal("falta el código de cactus")
	}
	// Del usuario (si las pruebas corren como root, que es cuando se puede).
	if os.Geteuid() == 0 {
		if s := st.Sys().(*syscall.Stat_t); s.Uid != 1000 || s.Gid != 1000 {
			t.Fatalf("dueño %d:%d", s.Uid, s.Gid)
		}
	}
}

// Si falla adentro, el binario copiado se saca: cactus-continue lo termina
// en el primer inicio (la línea de Niri solo lo abre si no está).
func TestFinishFailsBackToContinue(t *testing.T) {
	root, _ := fakeInstall(t, "1")
	bin := filepath.Join(t.TempDir(), "cactus")
	os.WriteFile(bin, []byte("binario"), 0o755)
	err := Finish(context.Background(), FinishOptions{Root: root, User: "ana", Binary: bin}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "cactus-continue") {
		t.Fatalf("err = %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "home", "ana", ".local", "bin", "cactus")); err == nil {
		t.Fatal("el binario tenía que sacarse")
	}
}

func TestFinishUnknownUser(t *testing.T) {
	root, _ := fakeInstall(t, "0")
	if err := Finish(context.Background(), FinishOptions{Root: root, User: "pepe", Binary: "/bin/true"}, &bytes.Buffer{}); err == nil {
		t.Fatal("un usuario que no existe tiene que dar error")
	}
}
