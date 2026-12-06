package setup

import (
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/oarpy/cactus/internal/plan"
	"github.com/oarpy/cactus/shell"
)

func TestCactushellStep(t *testing.T) {
	e, _ := testEnv(t, plan.Selection{
		"terminal": {"ghostty"}, "browser": {"zen"}, "files": {"yazi"}, "ide": {"neovim", "code"},
	})
	downloads := 0
	e.Download = func(_ context.Context, _, dst string) error {
		downloads++
		os.MkdirAll(filepath.Dir(dst), 0o755)
		return os.WriteFile(dst, []byte("ttf"), 0o644)
	}
	refreshed := 0
	e.RefreshFonts = func(context.Context) error { refreshed++; return nil }

	if _, err := cactushellStep(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(e.ConfigDir, "quickshell", "cactus")
	for _, f := range []string{"shell.qml", "theme/Theme.qml", "bar/Bar.qml", "dock/Dock.qml", "common/Pill.qml", "lock/LockState.qml", "lock/pam/password.conf"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Errorf("falta %s", f)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "embed.go")); err == nil {
		t.Error("no hay que copiar archivos de Go")
	}

	var cfg shellConfig
	if err := json.Unmarshal([]byte(read(t, filepath.Join(e.ConfigDir, "cactus", "shell.json"))), &cfg); err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, p := range cfg.Pinned {
		ids = append(ids, p.ID)
	}
	// yazi y neovim son de terminal: no van al dock.
	if strings.Join(ids, ",") != "com.mitchellh.ghostty,zen,code-oss" {
		t.Fatalf("fijadas: %v", ids)
	}
	if strings.Join(cfg.Tuna, " ") != "ghostty --class=dev.cactus.tuna -e /usr/bin/cactus tuna" {
		t.Fatalf("tuna: %v", cfg.Tuna)
	}
	if strings.Join(cfg.TunaChat, " ") != "ghostty --class=dev.cactus.tuna -e /usr/bin/cactus tuna chat" || cfg.Cactus != "/usr/bin/cactus" {
		t.Fatalf("tunaChat: %v, cactus: %q", cfg.TunaChat, cfg.Cactus)
	}
	if strings.Join(cfg.Tool, " ") != "ghostty --class=dev.cactus.tool -e /usr/bin/cactus" {
		t.Fatalf("tool: %v", cfg.Tool)
	}
	if cfg.LockAfterMinutes != 10 {
		t.Fatalf("lockAfterMinutes: %d", cfg.LockAfterMinutes)
	}
	if cfg.DockMode != "always" || cfg.DockSize != "medium" || !cfg.Animations {
		t.Fatalf("dock: %q %q, animaciones: %v", cfg.DockMode, cfg.DockSize, cfg.Animations)
	}
	// Seis tipografías (Material, Pixel Art, Bento y Neobrutalismo) y las
	// dos de íconos (Material Symbols).
	if downloads != len(ShellFonts) || len(ShellFonts) != 8 || refreshed != 1 {
		t.Fatalf("tipografías: %d descargas, %d fc-cache", downloads, refreshed)
	}

	// Un archivo viejo que ya no existe en cactushell se borra.
	os.WriteFile(filepath.Join(dir, "viejo.qml"), []byte("x"), 0o644)
	cactushellStep(context.Background(), e)
	if _, err := os.Stat(filepath.Join(dir, "viejo.qml")); err == nil {
		t.Error("los archivos viejos tienen que desaparecer")
	}
	if downloads != len(ShellFonts) {
		t.Error("las tipografías se bajan una sola vez")
	}

	// Si el usuario cambió los minutos del bloqueo (o lo apagó con 0), se respeta.
	cfgPath := filepath.Join(e.ConfigDir, "cactus", "shell.json")
	os.WriteFile(cfgPath, []byte(`{"lockAfterMinutes": 0}`), 0o644)
	cactushellStep(context.Background(), e)
	cfg = shellConfig{}
	json.Unmarshal([]byte(read(t, cfgPath)), &cfg)
	if cfg.LockAfterMinutes != 0 || len(cfg.Pinned) != 3 {
		t.Fatalf("después de rehacer: lockAfterMinutes %d, fijadas %d", cfg.LockAfterMinutes, len(cfg.Pinned))
	}
	// Lo elegido en Ajustes para el dock y las animaciones también se respeta;
	// un valor que no existe vuelve al de siempre.
	os.WriteFile(cfgPath, []byte(`{"dockMode": "auto", "dockSize": "enorme", "animations": false, "bar": {"position": "bottom", "layout": {"left": [["clock"]]}}}`), 0o644)
	cactushellStep(context.Background(), e)
	cfg = shellConfig{}
	json.Unmarshal([]byte(read(t, cfgPath)), &cfg)
	if cfg.DockMode != "auto" || cfg.DockSize != "medium" || cfg.Animations {
		t.Fatalf("dock: %q %q, animaciones: %v", cfg.DockMode, cfg.DockSize, cfg.Animations)
	}
	var bar struct {
		Position string                `json:"position"`
		Layout   map[string][][]string `json:"layout"`
	}
	if json.Unmarshal(cfg.Bar, &bar) != nil || bar.Position != "bottom" || bar.Layout["left"][0][0] != "clock" {
		t.Fatalf("la barra elegida tiene que quedar: %s", cfg.Bar)
	}
}

// Valida la sintaxis de cada QML con qmlformat de Qt 6, si está instalado.
func TestQMLSyntax(t *testing.T) {
	bin, err := exec.LookPath("qmlformat")
	if err != nil {
		bin = "/usr/lib/qt6/bin/qmlformat"
		if _, err := os.Stat(bin); err != nil {
			t.Skip("qmlformat no está instalado")
		}
	}
	tmp := t.TempDir()
	n := 0
	fs.WalkDir(shell.Files, "cactus", func(path string, d fs.DirEntry, _ error) error {
		if d.IsDir() || filepath.Ext(path) != ".qml" {
			return nil
		}
		b, _ := shell.Files.ReadFile(path)
		f := filepath.Join(tmp, strings.ReplaceAll(path, "/", "_"))
		os.WriteFile(f, b, 0o644)
		if out, err := exec.Command(bin, f).CombinedOutput(); err != nil {
			t.Errorf("%s: %v\n%s", path, err, out)
		}
		n++
		return nil
	})
	if n < 10 {
		t.Fatalf("solo se revisaron %d archivos", n)
	}
}

// Quickshell sirve los archivos de la shell con el esquema qs:, que Qt carga
// de forma asíncrona: un LazyLoader (o un QQmlComponent) con source nunca
// llega a crear nada. Los singletons con IPC (polkit, power, lock, tuna) además
// se tienen que crear al iniciar, desde shell.qml.
var lazySource = regexp.MustCompile(`LazyLoader\s*\{[^}]*\bsource:`)

func TestShellLoadsSingletons(t *testing.T) {
	fs.WalkDir(shell.Files, "cactus", func(path string, d fs.DirEntry, _ error) error {
		if d.IsDir() || filepath.Ext(path) != ".qml" {
			return nil
		}
		b, _ := shell.Files.ReadFile(path)
		if lazySource.Match(b) {
			t.Errorf("%s: LazyLoader con source no carga nada en Quickshell", path)
		}
		return nil
	})
	b, err := shell.Files.ReadFile("cactus/shell.qml")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"PowerMenu {}", "AuthDialog {}", ": LockState", ": PowerState", ": PolkitState", ": TunaState"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("shell.qml no tiene %q", want)
		}
	}
}

func TestNiriStartsCactushell(t *testing.T) {
	cfg := niriFor(t, plan.Defaults())
	if !strings.Contains(cfg, `spawn-at-startup "/usr/bin/cactus" "shell"`) {
		t.Fatal("Niri tiene que arrancar cactushell (con cactus shell, que guarda el registro)")
	}
}

// La shell se instala de una vez: si ya estaba igual no se toca, los
// archivos viejos desaparecen y no quedan carpetas temporales.
func TestInstallShellFilesSwaps(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "cactus")
	if err := installShellFiles(dir); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"shell.qml", "polkit/PolkitState.qml", "polkit/AuthDialog.qml"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Fatal(err)
		}
	}
	before, _ := os.Stat(dir)

	// Igual que antes: la carpeta es la misma (Quickshell no se recarga).
	if err := installShellFiles(dir); err != nil {
		t.Fatal(err)
	}
	same, _ := os.Stat(dir)
	if !os.SameFile(before, same) {
		t.Fatal("se rehízo la carpeta aunque no cambió nada")
	}

	// Con un archivo de más y uno cambiado, se reemplaza entera.
	os.WriteFile(filepath.Join(dir, "viejo.qml"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(dir, "shell.qml"), []byte("x"), 0o644)
	if err := installShellFiles(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "viejo.qml")); !os.IsNotExist(err) {
		t.Fatal("quedó un archivo viejo")
	}
	b, _ := os.ReadFile(filepath.Join(dir, "shell.qml"))
	want, _ := shell.Files.ReadFile("cactus/shell.qml")
	if string(b) != string(want) {
		t.Fatal("shell.qml no se actualizó")
	}
	entries, _ := os.ReadDir(parent)
	if len(entries) != 1 {
		t.Fatalf("quedaron carpetas de más: %v", entries)
	}
}

// El idioma de la interfaz sale del elegido en la instalación limpia o, en
// un sistema que ya existía, de LANG; después manda el de Ajustes.
func TestShellLanguage(t *testing.T) {
	quiet := func(e *Env) {
		e.Download = func(_ context.Context, _, dst string) error {
			os.MkdirAll(filepath.Dir(dst), 0o755)
			return os.WriteFile(dst, []byte("ttf"), 0o644)
		}
	}
	lang := func(e Env) string {
		var cfg shellConfig
		json.Unmarshal([]byte(read(t, filepath.Join(e.ConfigDir, "cactus", "shell.json"))), &cfg)
		return cfg.Language
	}

	e, _ := testEnv(t, plan.Selection{"language": {"ja_JP"}})
	quiet(&e)
	e.Lang = "en_US.UTF-8"
	cactushellStep(context.Background(), e)
	if l := lang(e); l != "ja" {
		t.Fatalf("con ja_JP en la selección: %q", l)
	}

	e, _ = testEnv(t, plan.Selection{})
	quiet(&e)
	e.Lang = "pt_BR.UTF-8"
	cactushellStep(context.Background(), e)
	if l := lang(e); l != "pt" {
		t.Fatalf("con LANG=pt_BR: %q", l)
	}
	// Lo que se eligió en Ajustes queda; un idioma que no existe, no.
	cfgPath := filepath.Join(e.ConfigDir, "cactus", "shell.json")
	os.WriteFile(cfgPath, []byte(`{"language": "en"}`), 0o644)
	cactushellStep(context.Background(), e)
	if l := lang(e); l != "en" {
		t.Fatalf("el elegido en Ajustes: %q", l)
	}
	os.WriteFile(cfgPath, []byte(`{"language": "klingon"}`), 0o644)
	cactushellStep(context.Background(), e)
	if l := lang(e); l != "pt" {
		t.Fatalf("un idioma que no existe: %q", l)
	}

	e, _ = testEnv(t, plan.Selection{})
	quiet(&e)
	e.Lang = "de_DE.UTF-8"
	cactushellStep(context.Background(), e)
	if l := lang(e); l != "es" {
		t.Fatalf("sin traducción, español: %q", l)
	}
}
