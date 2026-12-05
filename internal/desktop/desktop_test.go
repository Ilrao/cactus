package desktop

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Oarrrr/cactus/internal/theme"
)

func TestPowerActions(t *testing.T) {
	for _, l := range []string{"Bloquear", "Suspender", "Cerrar sesión", "Reiniciar", "Apagar"} {
		if _, ok := powerByLabel(l); !ok {
			t.Errorf("falta %s", l)
		}
	}
	a, _ := powerByLabel("Apagar")
	if strings.Join(a.Cmd, " ") != "systemctl poweroff" {
		t.Fatalf("apagar = %v", a.Cmd)
	}
	for _, a := range powerActions {
		if slices.Contains(a.Cmd, "sudo") || slices.Contains(a.Cmd, "pkexec") {
			t.Errorf("%s no necesita root", a.Label)
		}
	}
}

func TestLockArgsUsePalette(t *testing.T) {
	args := strings.Join(lockArgs(theme.Palettes["cactus-pixel"]), " ")
	if !strings.Contains(args, "--color 1F1D36") || !strings.Contains(args, "--key-hl-color A6E36F") {
		t.Fatalf("args: %s", args)
	}
	if strings.Contains(args, "#") {
		t.Fatal("swaylock espera colores sin #")
	}
}

func TestLockPrefersShell(t *testing.T) {
	origIPC, origSway := ShellIPC, swaylock
	defer func() { ShellIPC, swaylock = origIPC, origSway }()

	var calls []string
	swayRan := false
	swaylock = func(context.Context, ...string) error { swayRan = true; return nil }

	ShellIPC = func(_ context.Context, target, fn string) (string, error) {
		calls = append(calls, target+" "+fn)
		return "", nil
	}
	if err := Lock(context.Background(), theme.Palettes["cactus-noche"]); err != nil {
		t.Fatal(err)
	}
	if swayRan || strings.Join(calls, ",") != "lock lock" {
		t.Fatalf("con la shell corriendo: llamadas %v, swaylock %v", calls, swayRan)
	}

	ShellIPC = func(context.Context, string, string) (string, error) {
		return "", errors.New("No running instances")
	}
	if err := Lock(context.Background(), theme.Palettes["cactus-noche"]); err != nil {
		t.Fatal(err)
	}
	if !swayRan {
		t.Fatal("sin la shell tendría que usar swaylock")
	}
}

func TestLockedAsksShell(t *testing.T) {
	orig := ShellIPC
	defer func() { ShellIPC = orig }()
	ShellIPC = func(_ context.Context, target, fn string) (string, error) {
		if target != "lock" || fn != "isLocked" {
			t.Fatalf("llamada %s %s", target, fn)
		}
		return "true", nil
	}
	if !Locked(context.Background()) {
		t.Fatal("la shell dice que está bloqueada")
	}
}

func TestWallpaperListAndState(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"b.png", "a.JPG", "notas.txt", "c.webp"} {
		os.WriteFile(filepath.Join(dir, f), []byte("x"), 0o644)
	}
	os.Mkdir(filepath.Join(dir, "carpeta.png"), 0o755)
	w := Wallpapers{Dir: dir, State: filepath.Join(t.TempDir(), "cactus", "wallpaper")}
	got, err := w.List()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, []string{"a.JPG", "b.png", "c.webp"}) {
		t.Fatalf("got %v", got)
	}
	// Sin fondo guardado, Restore no hace nada.
	if err := w.Restore(); err != nil {
		t.Fatal(err)
	}
	if err := w.Set(filepath.Join(dir, "no-existe.png")); err == nil {
		t.Fatal("debería fallar con una imagen que no existe")
	}
}

func TestWallpaperMissingDir(t *testing.T) {
	w := Wallpapers{Dir: filepath.Join(t.TempDir(), "nada")}
	got, err := w.List()
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v", got, err)
	}
}
