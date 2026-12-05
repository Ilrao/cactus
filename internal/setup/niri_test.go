package setup

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Ilrao/cactus/internal/plan"
	kdl "github.com/sblinch/kdl-go"
)

func niriFor(t *testing.T, sel plan.Selection) string {
	t.Helper()
	e, _ := testEnv(t, sel)
	cfg, err := NiriConfig(e)
	if err != nil {
		t.Fatal(err)
	}
	// Sintaxis KDL válida (Niri usa KDL 1.0).
	if _, err := kdl.Parse(strings.NewReader(cfg)); err != nil {
		t.Fatalf("KDL inválido: %v\n%s", err, cfg)
	}
	return cfg
}

func TestNiriDefaults(t *testing.T) {
	sel := plan.Defaults()
	sel["keyboard"] = []string{"latam"}
	cfg := niriFor(t, sel)
	for _, want := range []string{
		`layout "latam"`,
		`spawn "ghostty"; }`,
		`spawn "zen-browser"; }`,
		`spawn "nautilus"; }`,
		`geometry-corner-radius 16`,
		`active-color "#9DD59A"`,
		`polkit-kde-authentication-agent-1`,
	} {
		if !strings.Contains(cfg, want) {
			t.Errorf("falta %q", want)
		}
	}
	if strings.Contains(cfg, "variant") {
		t.Error("latam no lleva variante")
	}
}

func TestNiriPixelVariantAndYazi(t *testing.T) {
	cfg := niriFor(t, plan.Selection{
		"style": {"pixel-art"}, "keyboard": {"us-intl"}, "terminal": {"ghostty"}, "files": {"yazi"},
	})
	for _, want := range []string{`variant "intl"`, `geometry-corner-radius 0`, `active-color "#A6E36F"`, `spawn "ghostty" "-e" "yazi"`} {
		if !strings.Contains(cfg, want) {
			t.Errorf("falta %q", want)
		}
	}
	if strings.Contains(cfg, "Mod+B") {
		t.Error("sin navegador elegido no debería haber atajo")
	}
}

func TestNiriFootYazi(t *testing.T) {
	cfg := niriFor(t, plan.Selection{"terminal": {"foot"}, "files": {"yazi"}})
	if !strings.Contains(cfg, `spawn "foot" "yazi"`) {
		t.Fatal("foot abre programas sin -e")
	}
}

func TestNiriIncludeKeepsUserConfig(t *testing.T) {
	e, _ := testEnv(t, plan.Defaults())
	main := filepath.Join(e.ConfigDir, "niri", "config.kdl")
	write(t, main, "binds {\n    Mod+T { spawn \"alacritty\"; }\n}\n")
	if _, err := niriStep(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	got := read(t, main)
	if !strings.HasPrefix(got, "binds {") || !strings.HasSuffix(got, niriInclude+"\n") {
		t.Fatalf("config.kdl:\n%s", got)
	}
}

func TestNiriCreatesConfig(t *testing.T) {
	e, _ := testEnv(t, plan.Defaults())
	if _, err := niriStep(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	got := read(t, filepath.Join(e.ConfigDir, "niri", "config.kdl"))
	if !strings.Contains(got, niriInclude) {
		t.Fatal("falta el include")
	}
	if _, err := os.Stat(filepath.Join(e.ConfigDir, "niri", "cactus.kdl")); err != nil {
		t.Fatal(err)
	}
}

func TestRootScript(t *testing.T) {
	script, notes := RootScript(plan.Selection{"login": {"tuigreet"}}, "sddm")
	if !strings.Contains(script, "/etc/greetd/config.toml") || !strings.Contains(script, "systemctl enable --force greetd.service") {
		t.Fatalf("script:\n%s", script)
	}
	if !strings.Contains(script, "--cmd niri-session") {
		t.Fatal("tuigreet tiene que abrir Niri")
	}
	if len(notes) != 1 || !strings.Contains(notes[0], "sddm") {
		t.Fatalf("notas: %v", notes)
	}
	if s, _ := RootScript(plan.Selection{"login": {"none"}}, ""); s != "" {
		t.Fatal("sin pantalla de inicio no hay nada que hacer")
	}
	if _, n := RootScript(plan.Selection{"login": {"tuigreet"}}, "greetd"); len(n) != 0 {
		t.Fatal("si ya es greetd no hay que avisar")
	}
}

// Se asegura de que el chequeo de KDL de arriba detecte errores de verdad.
func TestKDLParserCatchesErrors(t *testing.T) {
	if _, err := kdl.Parse(strings.NewReader("binds {\n    Mod+T { spawn \"foot\"; }\n")); err == nil {
		t.Fatal("una llave sin cerrar debería fallar")
	}
}
