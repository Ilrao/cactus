package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fakeRepo arma un "origin" con un cactus de juguete (imprime msg) y lo
// clona como lo deja install.sh. Devuelve el origin y la copia.
func fakeRepo(t *testing.T, msg string) (origin, dir string) {
	t.Helper()
	for _, b := range []string{"git", "go"} {
		if _, err := exec.LookPath(b); err != nil {
			t.Skip("falta " + b)
		}
	}
	root := t.TempDir()
	origin = filepath.Join(root, "origin")
	dir = filepath.Join(root, "cactus")
	git(t, "", "init", "-q", "-b", "main", origin)
	writeToy(t, origin, msg)
	commit(t, origin, "primera")
	git(t, "", "clone", "-q", "--depth", "1", "--branch", "main", "file://"+origin, dir)
	return origin, dir
}

func writeToy(t *testing.T, dir, msg string) {
	t.Helper()
	os.MkdirAll(filepath.Join(dir, "cmd", "cactus"), 0o755)
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module toy\n\ngo 1.21\n"), 0o644)
	src := "package main\n\nimport \"fmt\"\n\nfunc main() { fmt.Print(" + msg + ") }\n"
	if err := os.WriteFile(filepath.Join(dir, "cmd", "cactus", "main.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
}

func commit(t *testing.T, dir, m string) {
	t.Helper()
	git(t, dir, "add", "-A")
	git(t, dir, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", m)
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func quiet(ctx context.Context, dir, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOTOOLCHAIN=local")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v: %s", err, out)
	}
	return nil
}

func testUpdater(dir string) updater {
	return updater{
		Dir:    dir,
		Bin:    filepath.Join(filepath.Dir(dir), "bin", "cactus"),
		Out:    io.Discard,
		Run:    quiet,
		Output: outputIn,
	}
}

func runBin(t *testing.T, bin string) string {
	t.Helper()
	out, err := exec.Command(bin).Output()
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func TestUpdateUpToDate(t *testing.T) {
	_, dir := fakeRepo(t, `"vieja"`)
	u := testUpdater(dir)
	changed, err := u.Update(context.Background())
	if err != nil || changed {
		t.Fatalf("changed=%v err=%v", changed, err)
	}
	if _, err := os.Stat(u.Bin); err == nil {
		t.Fatal("sin cambios no tenía que compilar")
	}
	// Con --force compila igual.
	u.Force = true
	if changed, err := u.Update(context.Background()); err != nil || !changed {
		t.Fatalf("force: changed=%v err=%v", changed, err)
	}
	if got := runBin(t, u.Bin); got != "vieja" {
		t.Fatalf("binario: %q", got)
	}
}

func TestUpdateBuildsNewVersion(t *testing.T) {
	origin, dir := fakeRepo(t, `"vieja"`)
	writeToy(t, origin, `"nueva"`)
	commit(t, origin, "segunda")
	u := testUpdater(dir)
	changed, err := u.Update(context.Background())
	if err != nil || !changed {
		t.Fatalf("changed=%v err=%v", changed, err)
	}
	if got := runBin(t, u.Bin); got != "nueva" {
		t.Fatalf("binario: %q", got)
	}
	if _, err := os.Stat(u.Bin + ".new"); err == nil {
		t.Fatal("quedó el .new")
	}
	// La copia quedó en la rama, con el commit nuevo.
	out, _ := outputIn(context.Background(), dir, "git", "log", "-1", "--format=%s")
	if out != "segunda" {
		t.Fatalf("HEAD: %q", out)
	}
	// Y la próxima vez ya está al día.
	if changed, err := u.Update(context.Background()); err != nil || changed {
		t.Fatalf("segunda vez: changed=%v err=%v", changed, err)
	}
}

// Si el código nuevo no compila, el binario que andaba queda como estaba.
func TestUpdateKeepsBinaryWhenBuildFails(t *testing.T) {
	origin, dir := fakeRepo(t, `"vieja"`)
	u := testUpdater(dir)
	u.Force = true
	if _, err := u.Update(context.Background()); err != nil {
		t.Fatal(err)
	}
	writeToy(t, origin, `no compila`)
	commit(t, origin, "rota")
	u.Force = false
	if _, err := u.Update(context.Background()); err == nil || !strings.Contains(err.Error(), "compilar") {
		t.Fatalf("err=%v", err)
	}
	if got := runBin(t, u.Bin); got != "vieja" {
		t.Fatalf("binario: %q", got)
	}
	if _, err := os.Stat(u.Bin + ".new"); err == nil {
		t.Fatal("quedó el .new")
	}
}

func TestUpdateWithoutSource(t *testing.T) {
	u := testUpdater(filepath.Join(t.TempDir(), "nada"))
	_, err := u.Update(context.Background())
	if err == nil || !strings.Contains(err.Error(), "install.sh") {
		t.Fatalf("err=%v", err)
	}
}

func TestTidySetup(t *testing.T) {
	in := "\nConfigurando…\n::cactus:: phase setup\n::cactus:: steps 2\n::cactus:: step Tema\n::cactus:: step-done\n::cactus:: step cactushell\n::cactus:: step-done\n  ✓ Tema: Paleta Cactus noche\n  ✗ Shell predeterminada: zsh no está instalada\n"
	var b strings.Builder
	tidySetup(strings.NewReader(in), &b)
	want := "\n  · Tema\n  · cactushell\n  ✓ Tema: Paleta Cactus noche\n  ✗ Shell predeterminada: zsh no está instalada\n"
	if b.String() != want {
		t.Fatalf("%q", b.String())
	}
}
