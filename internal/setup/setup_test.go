package setup

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Oarrrr/cactus/internal/plan"
)

type fakeSys struct {
	shell   string
	changed []string
}

func testEnv(t *testing.T, sel plan.Selection) (Env, *fakeSys) {
	t.Helper()
	home := t.TempDir()
	sys := &fakeSys{shell: "/bin/bash"}
	apps := filepath.Join(home, "system-apps")
	return Env{
		Home:       home,
		ConfigDir:  filepath.Join(home, ".config"),
		DataDir:    filepath.Join(home, ".local", "share"),
		SystemApps: apps,
		CactusBin:  "/usr/bin/cactus",
		Download: func(_ context.Context, _, dst string) error {
			os.MkdirAll(filepath.Dir(dst), 0o755)
			return os.WriteFile(dst, []byte("modelo"), 0o644)
		},
		Sel:      sel,
		LookPath: func(n string) (string, error) { return "/usr/bin/" + n, nil },
		CurrentShell: func() (string, error) {
			return sys.shell, nil
		},
		ChangeShell: func(_ context.Context, p string) error {
			sys.changed = append(sys.changed, p)
			sys.shell = p
			return nil
		},
	}, sys
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			out[p] = read(t, p)
		}
		return nil
	})
	return out
}

func TestRunDefaultsIsIdempotent(t *testing.T) {
	e, sys := testEnv(t, plan.Defaults())
	for _, r := range Run(context.Background(), e) {
		if r.Err != nil {
			t.Fatalf("%s: %v", r.Step, r.Err)
		}
	}
	first := snapshot(t, e.Home)
	for _, r := range Run(context.Background(), e) {
		if r.Err != nil {
			t.Fatalf("segunda vez, %s: %v", r.Step, r.Err)
		}
	}
	second := snapshot(t, e.Home)
	if len(first) != len(second) {
		t.Fatalf("la segunda corrida cambió la cantidad de archivos")
	}
	for p, c := range first {
		if second[p] != c {
			t.Errorf("la segunda corrida cambió %s", p)
		}
	}
	if len(sys.changed) != 1 || sys.changed[0] != "/usr/bin/zsh" {
		t.Fatalf("chsh se llamó con %v", sys.changed)
	}
}

func TestShellAlreadySet(t *testing.T) {
	e, sys := testEnv(t, plan.Selection{"shell": {"zsh"}})
	sys.shell = "/usr/bin/zsh"
	if _, err := shellStep(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	if len(sys.changed) != 0 {
		t.Fatal("no debería llamar a chsh si la shell ya es la elegida")
	}
}

func TestShellNotInstalled(t *testing.T) {
	e, _ := testEnv(t, plan.Selection{"shell": {"fish"}})
	e.LookPath = func(string) (string, error) { return "", errors.New("no") }
	if _, err := shellStep(context.Background(), e); err == nil {
		t.Fatal("debería fallar si la shell no está instalada")
	}
}

func TestElectronFlagsKeepUserLines(t *testing.T) {
	e, _ := testEnv(t, plan.Selection{"ide": {"code"}, "browser": {"brave"}})
	user := filepath.Join(e.ConfigDir, "code-flags.conf")
	write(t, user, "--disable-gpu")
	if _, err := electronStep(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	got := read(t, user)
	if !strings.HasPrefix(got, "--disable-gpu\n") || !strings.Contains(got, "--ozone-platform=wayland") {
		t.Fatalf("code-flags.conf:\n%s", got)
	}
	if !strings.Contains(read(t, filepath.Join(e.ConfigDir, "brave-flags.conf")), "--ozone-platform=wayland") {
		t.Fatal("faltan los flags de Brave")
	}
}

func TestAndroidStudioDesktop(t *testing.T) {
	e, _ := testEnv(t, plan.Selection{"ide": {"android-studio"}})
	write(t, filepath.Join(e.SystemApps, "android-studio.desktop"),
		"[Desktop Entry]\nName=Android Studio\nExec=/opt/android-studio/bin/studio %f\n")
	if _, err := androidStudioStep(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	got := read(t, filepath.Join(e.DataDir, "applications", "android-studio.desktop"))
	want := "Exec=env _JAVA_OPTIONS=-Dawt.toolkit.name=WLToolkit /opt/android-studio/bin/studio %f"
	if !strings.Contains(got, want) || !strings.Contains(got, "Name=Android Studio") {
		t.Fatalf("desktop:\n%s", got)
	}
}

func TestAndroidStudioMissing(t *testing.T) {
	e, _ := testEnv(t, plan.Selection{"ide": {"android-studio"}})
	if _, err := androidStudioStep(context.Background(), e); err == nil {
		t.Fatal("debería avisar que no encontró el .desktop")
	}
}

func TestFootIncludeGoesFirst(t *testing.T) {
	e, _ := testEnv(t, plan.Selection{"style": {"pixel-art"}, "terminal": {"foot"}})
	ini := filepath.Join(e.ConfigDir, "foot", "foot.ini")
	write(t, ini, "font=JetBrains Mono:size=11\n\n[cursor]\nstyle=beam\n")
	if _, err := themeStep(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	got := read(t, ini)
	if !strings.HasPrefix(got, "include="+filepath.Join(e.ConfigDir, "foot", "cactus.ini")+"\n") {
		t.Fatalf("el include tiene que ir primero:\n%s", got)
	}
	if !strings.Contains(got, "[cursor]\nstyle=beam") {
		t.Fatal("se perdió la configuración del usuario")
	}
	if !strings.Contains(read(t, filepath.Join(e.ConfigDir, "foot", "cactus.ini")), "background=1F1D36") {
		t.Fatal("foot no recibió la paleta de Pixel Art")
	}
}

func TestAlacrittyExistingConfigUntouched(t *testing.T) {
	e, _ := testEnv(t, plan.Selection{"terminal": {"alacritty"}})
	cfg := filepath.Join(e.ConfigDir, "alacritty", "alacritty.toml")
	write(t, cfg, "[font]\nsize = 12\n")
	acts, err := themeStep(context.Background(), e)
	if err != nil {
		t.Fatal(err)
	}
	if read(t, cfg) != "[font]\nsize = 12\n" {
		t.Fatal("no se debe tocar un alacritty.toml existente")
	}
	if !strings.Contains(strings.Join(acts, "\n"), "general.import") {
		t.Fatal("debería explicar cómo incluir los colores")
	}
}

func TestGhosttyAndKitty(t *testing.T) {
	for term, cfg := range map[string]string{"ghostty": "config", "kitty": "kitty.conf"} {
		e, _ := testEnv(t, plan.Selection{"terminal": {term}})
		if _, err := themeStep(context.Background(), e); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(read(t, filepath.Join(e.ConfigDir, term, cfg)), "cactus.conf") {
			t.Errorf("%s: falta el include", term)
		}
		if !strings.Contains(read(t, filepath.Join(e.ConfigDir, "cactus", "theme.toml")), `style = "m3-expressive"`) {
			t.Errorf("%s: theme.toml sin estilo", term)
		}
	}
}

func TestLoginShell(t *testing.T) {
	p := filepath.Join(t.TempDir(), "passwd")
	write(t, p, "root:x:0:0::/root:/bin/bash\nana:x:1000:1000::/home/ana:/usr/bin/fish\n")
	got, err := loginShell(p, "ana")
	if err != nil || got != "/usr/bin/fish" {
		t.Fatalf("got %q, %v", got, err)
	}
}
