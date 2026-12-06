package snapshot

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestScriptsAreValidBash(t *testing.T) {
	for name, s := range map[string]string{"setup": SetupScript, "wrap": wrapScript, "undo": undoScript, "undoMany": undoManyScript} {
		if out, err := exec.Command("bash", "-n", "-c", s).CombinedOutput(); err != nil {
			t.Errorf("%s: %v\n%s", name, err, out)
		}
	}
}

// fakeSnapper pone un snapper falso que anota sus llamadas y crea una
// config de prueba en un /etc falso.
func fakeSnapper(t *testing.T, configured bool) (log string, run func(args ...string) (string, int)) {
	t.Helper()
	dir := t.TempDir()
	log = filepath.Join(dir, "log")
	os.WriteFile(filepath.Join(dir, "snapper"), []byte("#!/bin/sh\necho \"snapper $*\" >> "+log+"\ncase \"$*\" in *--print-number*) echo 41;; esac\n"), 0o755)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return log, func(args ...string) (string, int) {
		script := args[2]
		if !configured {
			script = strings.ReplaceAll(script, "/etc/snapper/configs/root", "/no/existe")
		} else {
			cfg := filepath.Join(dir, "root")
			os.WriteFile(cfg, nil, 0o644)
			script = strings.ReplaceAll(script, "/etc/snapper/configs/root", cfg)
		}
		cmd := exec.Command(args[0], append([]string{args[1], script}, args[3:]...)...)
		out, _ := cmd.CombinedOutput()
		return string(out), cmd.ProcessState.ExitCode()
	}
}

func TestWrapTakesPreAndPost(t *testing.T) {
	log, run := fakeSnapper(t, true)
	// El comando lleva comillas y un comentario: no tiene que romper el script.
	out, code := run(Wrap(`echo "hola 'mundo'"; exit 3 # fin`, "Tuna: probar")...)
	if code != 3 || !strings.Contains(out, "hola 'mundo'") {
		t.Fatalf("código %d, salida %q", code, out)
	}
	calls, _ := os.ReadFile(log)
	got := string(calls)
	if !strings.Contains(got, "create --type pre --print-number --cleanup-algorithm number --description Tuna: probar") {
		t.Errorf("falta el pre:\n%s", got)
	}
	if !strings.Contains(got, "create --type post --pre-number 41") {
		t.Errorf("falta el post con el número del pre:\n%s", got)
	}
}

func TestWrapWithoutSnapper(t *testing.T) {
	log, run := fakeSnapper(t, false)
	out, code := run(Wrap("echo sin snapshots", "x")...)
	if code != 0 || !strings.Contains(out, "sin snapshots") {
		t.Fatalf("%d %q", code, out)
	}
	if b, _ := os.ReadFile(log); len(b) != 0 {
		t.Fatalf("sin config no se llama a snapper: %s", b)
	}
}

func TestNeedsOwnSnapshot(t *testing.T) {
	for cmd, want := range map[string]bool{
		"pacman -S --needed foo":           false,
		"paru --sudo pkexec -S foo":        false,
		"rm -rf /etc/greetd":               true,
		"systemctl enable --now bluetooth": true,
		"   ":                              false,
	} {
		if got := NeedsOwnSnapshot(cmd); got != want {
			t.Errorf("%q = %v", cmd, got)
		}
	}
}

func TestDescribe(t *testing.T) {
	if got := Describe("Tuna:   rm\n -rf  x"); got != "Tuna: rm -rf x" {
		t.Fatalf("%q", got)
	}
	if got := Describe(strings.Repeat("a", 200)); len([]rune(got)) != 80 {
		t.Fatalf("largo %d", len([]rune(got)))
	}
}

func TestTakeMarkers(t *testing.T) {
	out, pres := TakeMarkers("hola\n" + Marker + "41\nchau\n" + Marker + "43\n")
	if out != "hola\nchau\n" || len(pres) != 2 || pres[0] != 41 || pres[1] != 43 {
		t.Fatalf("%q %v", out, pres)
	}
	if out, pres := TakeMarkers("nada"); out != "nada" || pres != nil {
		t.Fatalf("%q %v", out, pres)
	}
	if !strings.Contains(wrapScript, `echo "`+Marker+`$pre"`) {
		t.Fatal("Wrap no avisa el número del snapshot")
	}
}
