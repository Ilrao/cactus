// Package greeter instala la pantalla de inicio de cactus: greetd abre un
// Niri mínimo con la pantalla de cactushell (shell/cactus/greeter.qml, el
// diseño del bloqueo) y, al entrar, la sesión de Niri. Si la pantalla
// gráfica no arranca, greetd cae a tuigreet, así nunca queda sin poder
// entrar.
package greeter

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/system"
	"github.com/oarpy/cactus/internal/theme"
	"github.com/oarpy/cactus/shell"
)

// Rutas del sistema (relativas a Options.Root).
const (
	ShellDir   = "/usr/share/cactus/greeter"       // los QML
	ConfigDir  = "/etc/cactus/greeter"             // XDG_CONFIG_HOME de la pantalla: cactus/theme.toml…
	NiriConfig = "/etc/cactus/greeter/niri.kdl"    // el Niri de la pantalla
	Session    = "/usr/lib/cactus/greeter-session" // lo que corre greetd
	StateDir   = "/var/lib/cactus-greeter"         // último usuario (del usuario greeter)
	FontDir    = "/usr/local/share/fonts/cactus"   // tipografías e íconos, para todos
	GreetdConf = "/etc/greetd/config.toml"
	KeyboardID = "/etc/cactus/greeter/keyboard" // el teclado elegido, para update
)

// Font es una tipografía de cactushell: dónde bajarla y su archivo.
type Font struct{ URL, Name string }

// Options dice qué instalar.
type Options struct {
	User     string // el usuario del que se copian el tema, las tipografías y la foto
	Home     string // su home ("" = el de /etc/passwd)
	Keyboard string // ID del teclado (system.Keyboards)
	Fonts    []Font
	// Root es el prefijo de todas las rutas ("" = /): para las pruebas.
	Root string
	// Download baja un archivo (nil = curl).
	Download func(ctx context.Context, url, dst string) error
}

func (o Options) path(p string) string { return filepath.Join(o.Root, p) }

// Install deja todo listo. Corre como root.
func Install(ctx context.Context, o Options) ([]string, error) {
	if o.Home == "" && o.User != "" {
		if u, err := user.Lookup(o.User); err == nil {
			o.Home = u.HomeDir
		}
	}
	var out []string
	steps := []struct {
		what string
		run  func(context.Context, Options) error
	}{
		{i18n.Tf("Pantalla de inicio en %s", ShellDir), installShell},
		{i18n.T("Tema de la pantalla de inicio"), installTheme},
		{i18n.Tf("Tipografías en %s", FontDir), installFonts},
		{i18n.T("Niri de la pantalla de inicio"), installNiri},
		{i18n.T("greetd abre la pantalla de cactus (tuigreet si falla)"), installGreetd},
		{i18n.T("Foto y último usuario"), installState},
	}
	for _, s := range steps {
		if err := s.run(ctx, o); err != nil {
			return out, fmt.Errorf("%s: %w", s.what, err)
		}
		out = append(out, s.what)
	}
	return out, nil
}

func write(path, content string, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), mode)
}

// installShell copia la shell entera (el greeter usa los módulos del
// bloqueo, el tema y los componentes comunes). Se rehace cada vez.
func installShell(_ context.Context, o Options) error {
	dir := o.path(ShellDir)
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	return fs.WalkDir(shell.Files, "cactus", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) == ".go" {
			return err
		}
		b, err := shell.Files.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel("cactus", p)
		return write(filepath.Join(dir, rel), string(b), 0o644)
	})
}

// installTheme copia el tema del usuario (estilo y paleta ya resuelta); si
// no tiene, el de cactus.
func installTheme(_ context.Context, o Options) error {
	dst := o.path(filepath.Join(ConfigDir, "cactus"))
	src := filepath.Join(o.Home, ".config", "cactus")
	copied := 0
	for _, name := range []string{"theme.toml", "palette.json"} {
		b, err := os.ReadFile(filepath.Join(src, name))
		if err != nil || o.Home == "" {
			continue
		}
		if err := write(filepath.Join(dst, name), string(b), 0o644); err != nil {
			return err
		}
		copied++
	}
	if copied < 2 {
		s := theme.DefaultSettings()
		path := filepath.Join(dst, "theme.toml")
		if err := os.MkdirAll(dst, 0o755); err != nil {
			return err
		}
		if err := s.Save(path); err != nil {
			return err
		}
		if err := theme.SaveResolved(path, theme.Resolve(path, s)); err != nil {
			return err
		}
	}
	// El tema (estilo y colores) queda del usuario: así la pantalla de
	// inicio sigue al escritorio sin pedir la contraseña cada vez (ver
	// SyncTheme). Son datos que la pantalla solo lee; la carpeta, la shell y
	// todo lo demás siguen siendo de root.
	if err := chownToUser(o, filepath.Join(dst, "theme.toml"), filepath.Join(dst, "palette.json")); err != nil {
		return err
	}
	// Sin animaciones de salida largas: greetd espera que se cierre rápido.
	// Del shell.json del usuario solo se lleva el idioma.
	cfg := "{}\n"
	if o.Home != "" {
		cfg = greeterShellJSON(filepath.Join(src, "shell.json"))
	}
	return write(filepath.Join(dst, "shell.json"), cfg, 0o644)
}

// greeterShellJSON es el shell.json de la pantalla de inicio: el idioma del
// usuario (el de su shell.json), o vacío si no tiene uno de los de cactus.
func greeterShellJSON(userShellJSON string) string {
	var cfg struct {
		Language string `json:"language"`
	}
	if b, err := os.ReadFile(userShellJSON); err == nil && json.Unmarshal(b, &cfg) == nil && slices.Contains(system.UILanguages, cfg.Language) {
		return `{"language": "` + cfg.Language + `"}` + "\n"
	}
	return "{}\n"
}

// chownToUser le da los archivos al usuario de o (si existe y corremos como
// root; en las pruebas no se toca nada).
var chownToUser = func(o Options, paths ...string) error {
	if o.User == "" || os.Geteuid() != 0 {
		return nil
	}
	u, err := user.Lookup(o.User)
	if err != nil {
		return nil
	}
	uid, _ := strconv.Atoi(u.Uid)
	gid, _ := strconv.Atoi(u.Gid)
	for _, p := range paths {
		if _, err := os.Stat(p); err != nil {
			continue
		}
		if err := os.Chown(p, uid, gid); err != nil {
			return err
		}
	}
	return nil
}

// Estado del tema de la pantalla de inicio para el usuario que corre cactus.
const (
	ThemeNone      = "none"       // no está la pantalla de inicio de cactus
	ThemeWritable  = "ok"         // la puede actualizar sin contraseña
	ThemeNeedsAuth = "needs-auth" // hay que correr cactus greeter update una vez
)

// ThemeState dice si el tema de la pantalla de inicio se puede actualizar
// sin contraseña (root = "" para el sistema).
func ThemeState(root string) string {
	dst := filepath.Join(root, ConfigDir, "cactus")
	for _, name := range []string{"theme.toml", "palette.json"} {
		p := filepath.Join(dst, name)
		if _, err := os.Stat(p); err != nil {
			return ThemeNone
		}
		f, err := os.OpenFile(p, os.O_WRONLY, 0)
		if err != nil {
			return ThemeNeedsAuth
		}
		f.Close()
	}
	return ThemeWritable
}

// SyncTheme copia el tema del usuario (theme.toml y palette.json de
// srcDir, su ~/.config/cactus) a la pantalla de inicio, sin contraseña:
// escribe adentro de los archivos que greeter.Install le dio. Devuelve
// ThemeNone o ThemeNeedsAuth si no pudo.
func SyncTheme(root, srcDir string) (string, error) {
	state := ThemeState(root)
	if state != ThemeWritable {
		return state, nil
	}
	dst := filepath.Join(root, ConfigDir, "cactus")
	for _, name := range []string{"theme.toml", "palette.json"} {
		b, err := os.ReadFile(filepath.Join(srcDir, name))
		if err != nil {
			return state, err
		}
		// En el lugar (sin renombrar): la carpeta es de root.
		if err := os.WriteFile(filepath.Join(dst, name), b, 0o644); err != nil {
			return ThemeNeedsAuth, err
		}
	}
	return ThemeWritable, nil
}

// installFonts copia las tipografías del usuario o las baja.
func installFonts(ctx context.Context, o Options) error {
	dir := o.path(FontDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	download := o.Download
	if download == nil {
		download = curl
	}
	added := false
	for _, f := range o.Fonts {
		dst := filepath.Join(dir, f.Name)
		if _, err := os.Stat(dst); err == nil {
			continue
		}
		if b, err := os.ReadFile(filepath.Join(o.Home, ".local", "share", "fonts", "cactus", f.Name)); err == nil && o.Home != "" {
			if err := write(dst, string(b), 0o644); err != nil {
				return err
			}
		} else if err := download(ctx, f.URL, dst); err != nil {
			return err
		}
		added = true
	}
	if added && o.Root == "" {
		_ = exec.CommandContext(ctx, "fc-cache", "-f", dir).Run()
	}
	return nil
}

func curl(ctx context.Context, url, dst string) error {
	out, err := exec.CommandContext(ctx, "curl", "-fsSL", "--retry", "2", "-o", dst, url).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	return os.Chmod(dst, 0o644)
}

// NiriKDL es el Niri de la pantalla de inicio: el teclado elegido, sin
// atajos, y la pantalla de cactus. Cuando se entra, la pantalla se cierra
// (Greetd.launch) y Niri con ella; si la pantalla falla, se marca para que
// greeter-session abra tuigreet.
func NiriKDL(kb system.Keyboard) string {
	variant := ""
	if kb.Variant != "" {
		variant = "\n            variant " + strconv.Quote(kb.Variant)
	}
	return `// Pantalla de inicio de cactus. Generado por cactus greeter install.
input {
    keyboard {
        xkb {
            layout ` + strconv.Quote(kb.XKB) + variant + `
        }
        numlock
    }
    touchpad {
        tap
    }
}

hotkey-overlay {
    skip-at-startup
}

prefer-no-csd

environment {
    XDG_CONFIG_HOME "` + ConfigDir + `"
    QT_QPA_PLATFORM "wayland"
}

spawn-at-startup "sh" "-c" "qs -p ` + ShellDir + `/greeter.qml || touch \"$CACTUS_GREETER_FAILED\"; niri msg action quit --skip-confirmation"
`
}

func installNiri(_ context.Context, o Options) error {
	kb, ok := system.KeyboardByID(o.Keyboard)
	if !ok {
		kb, _ = system.KeyboardByID("us")
	}
	if err := write(o.path(NiriConfig), NiriKDL(kb), 0o644); err != nil {
		return err
	}
	return write(o.path(KeyboardID), kb.ID+"\n", 0o644)
}

// sessionScript es lo que corre greetd: el Niri de la pantalla de inicio
// y, si la pantalla de cactus no arranca, tuigreet.
const sessionScript = `#!/bin/bash
# Pantalla de inicio de cactus. Generado por cactus greeter install.
# Si la pantalla gráfica no arranca, tuigreet (en modo texto) para no
# quedar sin poder entrar.
export CACTUS_GREETER_FAILED
CACTUS_GREETER_FAILED=$(mktemp)
rm -f "$CACTUS_GREETER_FAILED"
niri -c ` + NiriConfig + `
code=$?
if [[ $code -ne 0 || -e $CACTUS_GREETER_FAILED ]] && command -v tuigreet >/dev/null; then
  rm -f "$CACTUS_GREETER_FAILED"
  exec tuigreet --time --remember --asterisks --greeting 'Bienvenido a cactus' --cmd niri-session
fi
rm -f "$CACTUS_GREETER_FAILED"
exit "$code"
`

// GreetdConfig hace que greetd abra la pantalla de cactus.
const GreetdConfig = `# Generado por cactus greeter install.
[terminal]
vt = 1

[default_session]
command = "` + Session + `"
user = "greeter"
`

func installGreetd(_ context.Context, o Options) error {
	if err := write(o.path(Session), sessionScript, 0o755); err != nil {
		return err
	}
	return write(o.path(GreetdConf), GreetdConfig, 0o644)
}

// installState crea la carpeta donde la pantalla recuerda el último
// usuario (del usuario greeter) y copia la foto (~/.face) a donde la busca.
func installState(_ context.Context, o Options) error {
	dir := o.path(StateDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if g, err := user.Lookup("greeter"); err == nil && o.Root == "" {
		uid, _ := strconv.Atoi(g.Uid)
		gid, _ := strconv.Atoi(g.Gid)
		if err := os.Chown(dir, uid, gid); err != nil {
			return err
		}
	}
	if o.User == "" || o.Home == "" {
		return nil
	}
	face, err := os.Open(filepath.Join(o.Home, ".face"))
	if err != nil {
		return nil
	}
	defer face.Close()
	dst := o.path(filepath.Join("/var/lib/AccountsService/icons", o.User))
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(f, face)
	return err
}

// SavedKeyboard es el teclado que se usó la última vez ("" si no hay).
func SavedKeyboard(root string) string {
	b, _ := os.ReadFile(filepath.Join(root, KeyboardID))
	return strings.TrimSpace(string(b))
}
