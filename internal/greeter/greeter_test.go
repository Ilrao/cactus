package greeter

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	kdl "github.com/sblinch/kdl-go"

	"github.com/oarpy/cactus/internal/system"
)

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestInstall(t *testing.T) {
	root := t.TempDir()
	home := t.TempDir()
	// El usuario tiene su tema, una tipografía ya bajada y su foto.
	os.MkdirAll(filepath.Join(home, ".config", "cactus"), 0o755)
	os.WriteFile(filepath.Join(home, ".config", "cactus", "theme.toml"), []byte("style = \"pixel-art\"\npalette = \"oasis\"\n"), 0o644)
	os.WriteFile(filepath.Join(home, ".config", "cactus", "palette.json"), []byte(`{"shell":{"bg":"#000000"}}`), 0o644)
	os.WriteFile(filepath.Join(home, ".config", "cactus", "shell.json"), []byte(`{"language": "ja", "dockMode": "auto"}`), 0o644)
	os.MkdirAll(filepath.Join(home, ".local", "share", "fonts", "cactus"), 0o755)
	os.WriteFile(filepath.Join(home, ".local", "share", "fonts", "cactus", "A.ttf"), []byte("a"), 0o644)
	os.WriteFile(filepath.Join(home, ".face"), []byte("foto"), 0o644)

	var downloaded []string
	o := Options{
		User: "ana", Home: home, Keyboard: "latam", Root: root,
		Fonts: []Font{{"https://x/A.ttf", "A.ttf"}, {"https://x/B.ttf", "B.ttf"}},
		Download: func(_ context.Context, url, dst string) error {
			downloaded = append(downloaded, url)
			return os.WriteFile(dst, []byte("b"), 0o644)
		},
	}
	done, err := Install(context.Background(), o)
	if err != nil {
		t.Fatal(err, done)
	}

	// La shell con su archivo de entrada y los módulos que usa.
	for _, f := range []string{"greeter.qml", "greeter/GreeterState.qml", "lock/LockScreen.qml", "theme/Theme.qml"} {
		if _, err := os.Stat(filepath.Join(root, ShellDir, f)); err != nil {
			t.Errorf("falta %s: %v", f, err)
		}
	}
	// El tema del usuario.
	if got := read(t, filepath.Join(root, ConfigDir, "cactus", "theme.toml")); !strings.Contains(got, "oasis") {
		t.Errorf("tema: %s", got)
	}
	// De su shell.json, solo el idioma.
	if got := read(t, filepath.Join(root, ConfigDir, "cactus", "shell.json")); strings.TrimSpace(got) != `{"language": "ja"}` {
		t.Errorf("shell.json: %s", got)
	}
	// Las tipografías: copia la que tiene el usuario y baja la que falta.
	if read(t, filepath.Join(root, FontDir, "A.ttf")) != "a" || read(t, filepath.Join(root, FontDir, "B.ttf")) != "b" || len(downloaded) != 1 {
		t.Errorf("tipografías; bajadas: %v", downloaded)
	}
	// Niri con el teclado elegido.
	niri := read(t, filepath.Join(root, NiriConfig))
	if !strings.Contains(niri, `layout "latam"`) || !strings.Contains(niri, "qs -p "+ShellDir+"/greeter.qml") {
		t.Errorf("niri.kdl:\n%s", niri)
	}
	if SavedKeyboard(root) != "latam" {
		t.Errorf("teclado guardado: %q", SavedKeyboard(root))
	}
	// greetd abre la sesión de cactus, que es ejecutable.
	if !strings.Contains(read(t, filepath.Join(root, GreetdConf)), `command = "`+Session+`"`) {
		t.Error("greetd no abre la pantalla de cactus")
	}
	if st, err := os.Stat(filepath.Join(root, Session)); err != nil || st.Mode()&0o111 == 0 {
		t.Errorf("greeter-session tiene que ser ejecutable: %v", err)
	}
	if read(t, filepath.Join(root, "/var/lib/AccountsService/icons/ana")) != "foto" {
		t.Error("falta la foto")
	}

	// Otra vez: no baja de nuevo lo que ya está.
	if _, err := Install(context.Background(), o); err != nil || len(downloaded) != 1 {
		t.Fatalf("%v, bajadas %d", err, len(downloaded))
	}
}

// Sin tema del usuario, el de cactus (y su paleta resuelta).
func TestInstallDefaultTheme(t *testing.T) {
	root := t.TempDir()
	_, err := Install(context.Background(), Options{Root: root, Keyboard: "no-existe", Download: func(context.Context, string, string) error { return nil }})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, ConfigDir, "cactus", "palette.json")); err != nil {
		t.Fatal("falta palette.json")
	}
	if !strings.Contains(read(t, filepath.Join(root, NiriConfig)), `layout "us"`) {
		t.Error("un teclado desconocido cae en us")
	}
}

// El niri.kdl es KDL válido, también con variante de teclado.
func TestNiriKDLParses(t *testing.T) {
	for _, kb := range system.Keyboards {
		if _, err := kdl.Parse(strings.NewReader(NiriKDL(kb))); err != nil {
			t.Fatalf("%s: %v\n%s", kb.ID, err, NiriKDL(kb))
		}
	}
}

// greeter-session es bash válido.
func TestSessionScriptSyntax(t *testing.T) {
	f := filepath.Join(t.TempDir(), "s")
	os.WriteFile(f, []byte(sessionScript), 0o755)
	if out, err := exec.Command("bash", "-n", f).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}

// greeter-session: si la pantalla de cactus anda, sale con su código; si
// falla, abre tuigreet.
func TestSessionFallsBackToTuigreet(t *testing.T) {
	for _, c := range []struct {
		name, niri string
		tuigreet   bool
	}{
		{"anda", "exit 0", false},
		{"la pantalla falla", `touch "$CACTUS_GREETER_FAILED"; exit 0`, true},
		{"niri falla", "exit 1", true},
	} {
		dir := t.TempDir()
		log := filepath.Join(dir, "log")
		os.WriteFile(filepath.Join(dir, "niri"), []byte("#!/bin/bash\n"+c.niri+"\n"), 0o755)
		os.WriteFile(filepath.Join(dir, "tuigreet"), []byte("#!/bin/bash\necho tuigreet > "+log+"\n"), 0o755)
		script := filepath.Join(dir, "session")
		os.WriteFile(script, []byte(sessionScript), 0o755)
		cmd := exec.Command("bash", script)
		cmd.Env = append(os.Environ(), "PATH="+dir+":/usr/bin:/bin")
		cmd.Run()
		_, err := os.Stat(log)
		if ran := err == nil; ran != c.tuigreet {
			t.Errorf("%s: tuigreet corrió = %v", c.name, ran)
		}
	}
}

// El tema de la pantalla de inicio sigue al del usuario sin contraseña
// cuando sus archivos se pueden escribir; si no, avisa que hay que
// autorizarla una vez.
func TestSyncTheme(t *testing.T) {
	root := t.TempDir()
	if got := ThemeState(root); got != ThemeNone {
		t.Fatalf("sin pantalla de inicio: %q", got)
	}
	dst := filepath.Join(root, ConfigDir, "cactus")
	os.MkdirAll(dst, 0o755)
	os.WriteFile(filepath.Join(dst, "theme.toml"), []byte("viejo"), 0o644)
	os.WriteFile(filepath.Join(dst, "palette.json"), []byte("viejo"), 0o644)

	src := t.TempDir()
	os.WriteFile(filepath.Join(src, "theme.toml"), []byte(`style = "neo-brutalism"`), 0o644)
	os.WriteFile(filepath.Join(src, "palette.json"), []byte(`{"name":"papel"}`), 0o644)
	state, err := SyncTheme(root, src)
	if err != nil || state != ThemeWritable {
		t.Fatalf("%q %v", state, err)
	}
	if b, _ := os.ReadFile(filepath.Join(dst, "theme.toml")); string(b) != `style = "neo-brutalism"` {
		t.Fatalf("no se copió: %q", b)
	}

	if os.Geteuid() != 0 {
		os.Chmod(filepath.Join(dst, "palette.json"), 0o444)
		if got := ThemeState(root); got != ThemeNeedsAuth {
			t.Fatalf("sin permiso: %q", got)
		}
	}
}
