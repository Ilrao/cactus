package setup

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"

	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/termcolors"
	"github.com/oarpy/cactus/internal/theme"
)

// shellStep pone como predeterminada la shell elegida.
func shellStep(ctx context.Context, e Env) ([]string, error) {
	sh := e.chosen("shell")
	if len(sh) == 0 {
		return []string{i18n.T("No se eligió shell")}, nil
	}
	path, err := e.LookPath(sh[0])
	if err != nil {
		return nil, i18n.Errorf("%s no está instalada", sh[0])
	}
	current, err := e.CurrentShell()
	if err == nil && filepath.Base(current) == filepath.Base(path) {
		return []string{i18n.Tf("%s ya es tu shell", sh[0])}, nil
	}
	if err := e.ChangeShell(ctx, path); err != nil {
		return nil, i18n.Errorf("no se pudo cambiar la shell: %w", err)
	}
	return []string{i18n.Tf("Tu shell ahora es %s (se aplica en la próxima sesión)", sh[0])}, nil
}

// waylandEnvStep fija variables para que las apps prefieran Wayland. La
// sesión de systemd del usuario lee ~/.config/environment.d al iniciar Niri.
func waylandEnvStep(_ context.Context, e Env) ([]string, error) {
	path := filepath.Join(e.ConfigDir, "environment.d", "90-cactus-wayland.conf")
	content := `# Generado por cactus: las apps usan Wayland nativo, nunca X11.
ELECTRON_OZONE_PLATFORM_HINT=wayland
QT_QPA_PLATFORM=wayland
MOZ_ENABLE_WAYLAND=1
`
	changed, err := writeFile(path, content)
	if err != nil {
		return nil, err
	}
	return done(changed, i18n.Tf("Escrito %s", e.rel(path)), i18n.Tf("%s ya estaba al día", e.rel(path))), nil
}

// electronFlags son los archivos de flags que leen los lanzadores de Arch.
var electronFlags = []struct {
	category, option, file string
}{
	{"ide", "code", "code-flags.conf"},
	{"browser", "brave", "brave-flags.conf"},
}

var waylandFlags = []string{"--ozone-platform=wayland", "--enable-features=WaylandWindowDecorations"}

func electronStep(_ context.Context, e Env) ([]string, error) {
	var out []string
	for _, f := range electronFlags {
		if !e.has(f.category, f.option) {
			continue
		}
		path := filepath.Join(e.ConfigDir, f.file)
		changed := false
		for _, flag := range waylandFlags {
			c, err := ensureLine(path, flag, false)
			if err != nil {
				return out, err
			}
			changed = changed || c
		}
		out = append(out, done(changed, i18n.Tf("Flags de Wayland en %s", e.rel(path)), i18n.Tf("%s ya tenía los flags", e.rel(path)))...)
	}
	if len(out) == 0 {
		out = []string{i18n.T("No hay apps Electron para configurar")}
	}
	return out, nil
}

// androidStudioStep crea un acceso directo propio de Android Studio que lo
// abre con el toolkit Wayland de JetBrains (WLToolkit) en vez de XWayland.
func androidStudioStep(_ context.Context, e Env) ([]string, error) {
	if !e.has("ide", "android-studio") {
		return []string{i18n.T("Android Studio no se eligió")}, nil
	}
	src := filepath.Join(e.SystemApps, "android-studio.desktop")
	b, err := os.ReadFile(src)
	if err != nil {
		return nil, i18n.Errorf("no se encontró %s; instalá Android Studio y volvé a correr cactus setup", src)
	}
	const prefix = "env _JAVA_OPTIONS=-Dawt.toolkit.name=WLToolkit "
	var lines []string
	sc := bufio.NewScanner(strings.NewReader(string(b)))
	for sc.Scan() {
		l := sc.Text()
		if cmd, ok := strings.CutPrefix(l, "Exec="); ok && !strings.HasPrefix(cmd, "env _JAVA_OPTIONS=") {
			l = "Exec=" + prefix + cmd
		}
		lines = append(lines, l)
	}
	dst := filepath.Join(e.DataDir, "applications", "android-studio.desktop")
	changed, err := writeFile(dst, strings.Join(lines, "\n")+"\n")
	if err != nil {
		return nil, err
	}
	return done(changed, i18n.Tf("Android Studio abre en Wayland nativo (%s)", e.rel(dst)), i18n.T("Android Studio ya estaba configurado")), nil
}

// SystemEnv arma el Env real del usuario actual.
func SystemEnv(home string) Env {
	return SystemEnvTo(home, os.Stdout)
}

// SystemEnvTo es SystemEnv con lo que imprimen los comandos en out (la
// pantalla de progreso lo junta en el registro).
func SystemEnvTo(home string, out io.Writer) Env {
	return Env{
		Home:       home,
		ConfigDir:  filepath.Join(home, ".config"),
		DataDir:    filepath.Join(home, ".local", "share"),
		SystemApps: "/usr/share/applications",
		LookPath:   exec.LookPath,
		CactusBin:  cactusBin(),
		Lang:       os.Getenv("LANG"),
		RefreshFonts: func(ctx context.Context) error {
			return exec.CommandContext(ctx, "fc-cache", "-f").Run()
		},
		SystemctlUser: func(ctx context.Context, args ...string) error {
			out, err := exec.CommandContext(ctx, "systemctl", append([]string{"--user"}, args...)...).CombinedOutput()
			if err != nil {
				return fmt.Errorf("systemctl --user %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
			}
			return nil
		},
		InstallClaudeCode: func(ctx context.Context) error {
			cmd := exec.CommandContext(ctx, "bash", "-c", "curl -fsSL https://claude.ai/install.sh | bash")
			cmd.Stdout, cmd.Stderr = out, out
			return cmd.Run()
		},
		Gsettings: func(ctx context.Context, args ...string) error {
			if _, err := exec.LookPath("gsettings"); err != nil {
				return err
			}
			return exec.CommandContext(ctx, "gsettings", args...).Run()
		},
		LiveTerminals: func(p theme.Palette) int {
			return termcolors.Broadcast("/dev/pts", os.Getuid(), termcolors.Sequences(p))
		},
		Tmux: func(ctx context.Context, args ...string) error {
			return exec.CommandContext(ctx, "tmux", args...).Run()
		},
		Run: func(ctx context.Context, name string, args ...string) error {
			b, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
			if err != nil {
				return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(b)))
			}
			return nil
		},
		Cactus: func(ctx context.Context, args ...string) error {
			out, err := exec.CommandContext(ctx, cactusBin(), args...).CombinedOutput()
			if err != nil {
				return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
			}
			return nil
		},
		CurrentShell: func() (string, error) {
			u, err := user.Current()
			if err != nil {
				return "", err
			}
			return loginShell("/etc/passwd", u.Username)
		},
		ChangeShell: func(ctx context.Context, path string) error {
			cmd := exec.CommandContext(ctx, "chsh", "-s", path)
			cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
			return cmd.Run()
		},
	}
}

// loginShell lee la shell de un usuario desde un archivo con formato passwd.
func loginShell(passwd, username string) (string, error) {
	b, err := os.ReadFile(passwd)
	if err != nil {
		return "", err
	}
	for _, l := range strings.Split(string(b), "\n") {
		f := strings.Split(l, ":")
		if len(f) >= 7 && f[0] == username {
			return f[6], nil
		}
	}
	return "", i18n.Errorf("no se encontró el usuario %s", username)
}

// cactusBin devuelve la ruta real del binario que se está ejecutando.
func cactusBin() string {
	p, err := os.Executable()
	if err != nil {
		return "cactus"
	}
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return p
}
