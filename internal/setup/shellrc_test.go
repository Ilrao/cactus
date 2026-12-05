package setup

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Oarrrr/cactus/internal/plan"
)

func TestShellConfigZsh(t *testing.T) {
	e, _ := testEnv(t, plan.Selection{"shell": {"zsh"}})
	zshrc := filepath.Join(e.Home, ".zshrc")
	write(t, zshrc, "export EDITOR=nvim\nZSH_THEME=agnoster\n")
	if _, err := shellConfigStep(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	user := read(t, zshrc)
	line := `[[ -r ~/.config/cactus/shell/zshrc ]] && source ~/.config/cactus/shell/zshrc  # cactus: oh-my, autocompletado y prompt`
	if !strings.HasPrefix(user, "export EDITOR=nvim\nZSH_THEME=agnoster\n") || !strings.HasSuffix(user, line+"\n") {
		t.Fatalf("~/.zshrc: lo del usuario queda y la línea va al final:\n%s", user)
	}
	rc := read(t, filepath.Join(e.ConfigDir, "cactus", "shell", "zshrc"))
	for _, want := range []string{
		"ZSH_CUSTOM=${ZSH_CUSTOM:-" + filepath.Join(e.ConfigDir, "cactus", "shell", "oh-my-zsh") + "}",
		"ZSH_THEME=${ZSH_THEME:-cactus}", // respeta el ZSH_THEME del usuario
		"source $ZSH/oh-my-zsh.sh",
		"zsh-autosuggestions.zsh",
		"zsh-syntax-highlighting.zsh",
	} {
		if !strings.Contains(rc, want) {
			t.Errorf("falta %q en el zshrc de cactus", want)
		}
	}
	if strings.Index(rc, "zsh-syntax-highlighting.zsh") < strings.Index(rc, "zsh-autosuggestions.zsh") {
		t.Error("zsh-syntax-highlighting tiene que cargarse al final")
	}
	theme := read(t, filepath.Join(e.ConfigDir, "cactus", "shell", "oh-my-zsh", "themes", "cactus.zsh-theme"))
	if !strings.Contains(theme, "$(git_prompt_info)") || !strings.Contains(theme, "[%*]") {
		t.Errorf("tema de zsh:\n%s", theme)
	}

	// La segunda vez no cambia nada ni repite la línea.
	acts, _ := shellConfigStep(context.Background(), e)
	if strings.Count(read(t, zshrc), "cactus/shell/zshrc") != 2 || acts[0] != "zsh ya estaba configurada" {
		t.Fatalf("no es idempotente: %v\n%s", acts, read(t, zshrc))
	}
}

func TestShellConfigBash(t *testing.T) {
	e, _ := testEnv(t, plan.Selection{"shell": {"bash"}})
	if _, err := shellConfigStep(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(read(t, filepath.Join(e.Home, ".bashrc")), "source ~/.config/cactus/shell/bashrc") {
		t.Fatal("~/.bashrc tiene que cargar el bashrc de cactus")
	}
	rc := read(t, filepath.Join(e.ConfigDir, "cactus", "shell", "bashrc"))
	if strings.Contains(rc, "ble.sh") || strings.Contains(rc, "BLE_VERSION") || strings.Contains(rc, "ble-attach") || strings.Contains(rc, "blesh") {
		t.Error("ble.sh ya no se usa")
	}
	for _, want := range []string{"oh-my-bash.sh", "bash_completion", "__cactus_prompt", `OSH_THEME=""`} {
		if !strings.Contains(rc, want) {
			t.Errorf("falta %q en el bashrc de cactus", want)
		}
	}
}

func TestShellConfigFish(t *testing.T) {
	e, _ := testEnv(t, plan.Selection{"shell": {"fish"}})
	clones := 0
	e.Clone = func(_ context.Context, url, dst string) error {
		clones++
		if url != OhMyFishURL {
			t.Errorf("url %s", url)
		}
		write(t, filepath.Join(dst, "init.fish"), "# omf")
		return nil
	}
	if _, err := shellConfigStep(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{
		filepath.Join(e.ConfigDir, "fish", "conf.d", "omf.fish"):                    "source $OMF_PATH/init.fish",
		filepath.Join(e.ConfigDir, "omf", "theme"):                                  "cactus\n",
		filepath.Join(e.ConfigDir, "omf", "themes", "cactus", "fish_prompt.fish"):   "function fish_prompt",
		filepath.Join(e.ConfigDir, "omf", "themes", "cactus", "fish_greeting.fish"): "function fish_greeting",
	} {
		if !strings.Contains(read(t, path), want) {
			t.Errorf("%s: falta %q", path, want)
		}
	}

	// Si el usuario eligió otro tema con omf, se respeta; oh-my-fish no se
	// vuelve a bajar.
	write(t, filepath.Join(e.ConfigDir, "omf", "theme"), "bobthefish\n")
	if _, err := shellConfigStep(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	if read(t, filepath.Join(e.ConfigDir, "omf", "theme")) != "bobthefish\n" || clones != 1 {
		t.Fatalf("tema %q, bajadas %d", read(t, filepath.Join(e.ConfigDir, "omf", "theme")), clones)
	}
}

func TestShellConfigFishCloneFails(t *testing.T) {
	e, _ := testEnv(t, plan.Selection{"shell": {"fish"}})
	e.Clone = func(context.Context, string, string) error { return errors.New("sin red") }
	if _, err := shellConfigStep(context.Background(), e); err == nil || !strings.Contains(err.Error(), "oh-my-fish") {
		t.Fatalf("err = %v", err)
	}
	if _, err := os.Stat(filepath.Join(e.ConfigDir, "fish", "conf.d", "omf.fish")); err == nil {
		t.Fatal("sin oh-my-fish no se escribe el omf.fish (fish daría error al abrir)")
	}
}

// Los archivos generados tienen que ser válidos para cada shell (si está
// instalada: zsh -n, bash -n, fish -n).
func TestShellConfigSyntax(t *testing.T) {
	for _, c := range []struct{ shell, file string }{
		{"zsh", ".config/cactus/shell/zshrc"},
		{"zsh", ".config/cactus/shell/oh-my-zsh/themes/cactus.zsh-theme"},
		{"bash", ".config/cactus/shell/bashrc"},
		{"fish", ".config/omf/themes/cactus/fish_prompt.fish"},
		{"fish", ".config/fish/conf.d/omf.fish"},
		{"fish", ".config/fish/conf.d/cactus-path.fish"},
	} {
		bin, err := exec.LookPath(c.shell)
		if err != nil {
			t.Logf("%s no está instalada: no se revisa %s", c.shell, c.file)
			continue
		}
		e, _ := testEnv(t, plan.Selection{"shell": {c.shell}})
		e.Clone = func(_ context.Context, _, dst string) error {
			write(t, filepath.Join(dst, "init.fish"), "")
			return nil
		}
		if _, err := shellConfigStep(context.Background(), e); err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command(bin, "-n", filepath.Join(e.Home, c.file)).CombinedOutput(); err != nil {
			t.Errorf("%s -n %s: %v\n%s", c.shell, c.file, err, out)
		}
	}
}

// Las tres shells suman ~/.local/bin (donde está cactus) al PATH una sola
// vez, aunque el archivo se cargue de nuevo; bash también sin terminal.
func TestShellConfigLocalBinPath(t *testing.T) {
	for _, c := range []struct{ shell, file, script string }{
		{"bash", ".config/cactus/shell/bashrc", `source "$1"; source "$1"; printf %s "$PATH"`},
		{"zsh", ".config/cactus/shell/zshrc", `source "$1"; source "$1"; printf %s "$PATH"`},
		{"fish", ".config/fish/conf.d/cactus-path.fish", `source $argv[1]; source $argv[1]; string join : $PATH`},
	} {
		bin, err := exec.LookPath(c.shell)
		if err != nil {
			t.Logf("%s no está instalada: no se prueba", c.shell)
			continue
		}
		e, _ := testEnv(t, plan.Selection{"shell": {c.shell}})
		e.Clone = func(_ context.Context, _, dst string) error {
			write(t, filepath.Join(dst, "init.fish"), "")
			return nil
		}
		if _, err := shellConfigStep(context.Background(), e); err != nil {
			t.Fatal(err)
		}
		args := []string{"-c", c.script, c.shell, filepath.Join(e.Home, c.file)}
		if c.shell == "fish" {
			args = []string{"--no-config", "-c", c.script, filepath.Join(e.Home, c.file)}
		}
		cmd := exec.Command(bin, args...)
		cmd.Env = []string{"HOME=" + e.Home, "PATH=/usr/local/bin:/usr/bin"}
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", c.shell, err, out)
		}
		want := e.Home + "/.local/bin:/usr/local/bin:/usr/bin"
		if got := strings.TrimSuffix(string(out), "\n"); got != want {
			t.Errorf("%s: PATH = %q, se esperaba %q", c.shell, got, want)
		}
	}
}
