package fresh

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeBin escribe un script ejecutable en dir.
func fakeBin(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestEnsureArchinstallInstallsIt(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "pacman.log")
	// El pacman falso anota sus argumentos y "instala" archinstall.
	fakeBin(t, dir, "pacman", `echo "$*" > "`+log+`"
printf '#!/bin/sh\n' > "`+dir+`/archinstall"; /usr/bin/chmod +x "`+dir+`/archinstall"
`)
	t.Setenv("PATH", dir)
	var out bytes.Buffer
	if err := EnsureArchinstall(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(log)
	if got := strings.TrimSpace(string(b)); got != "-Sy --needed --noconfirm archinstall" {
		t.Fatalf("pacman %q", got)
	}
	if !strings.Contains(out.String(), "archinstall") {
		t.Fatalf("tiene que avisar que lo instala: %q", out.String())
	}
}

func TestEnsureArchinstallAlreadyThere(t *testing.T) {
	dir := t.TempDir()
	fakeBin(t, dir, "archinstall", "")
	fakeBin(t, dir, "pacman", "exit 1\n") // no se tiene que llamar
	t.Setenv("PATH", dir)
	var out bytes.Buffer
	if err := EnsureArchinstall(context.Background(), &out); err != nil || out.Len() != 0 {
		t.Fatalf("err=%v out=%q", err, out.String())
	}
}

func TestEnsureArchinstallFails(t *testing.T) {
	dir := t.TempDir()
	fakeBin(t, dir, "pacman", "exit 1\n")
	t.Setenv("PATH", dir)
	if err := EnsureArchinstall(context.Background(), &bytes.Buffer{}); err == nil {
		t.Fatal("si pacman falla tiene que dar error")
	}
}
