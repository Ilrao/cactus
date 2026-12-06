// Package setup configura el sistema después de instalar los paquetes.
//
// Todo corre como el usuario, sin root: escribe archivos en su home y, para
// cambiar la shell, usa chsh (que pide la contraseña del propio usuario).
//
// Nunca pisa la configuración del usuario: cactus escribe sus propios
// archivos y, cuando hace falta, agrega una línea que los incluye.
package setup

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/oarpy/cactus/internal/fans"
	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/plan"
	"github.com/oarpy/cactus/internal/theme"
)

// Env es todo lo que necesitan los pasos. En los tests apunta a carpetas
// temporales y reemplaza las funciones que tocan el sistema.
type Env struct {
	Home       string // home del usuario
	ConfigDir  string // normalmente ~/.config
	DataDir    string // normalmente ~/.local/share
	SystemApps string // normalmente /usr/share/applications
	CactusBin  string // ruta absoluta del binario de cactus, para los atajos de Niri
	Lang       string // LANG del usuario: el idioma de la interfaz si la selección no trae uno
	// greeterRoot es el prefijo de las rutas de la pantalla de inicio ("" = /;
	// las pruebas usan una carpeta temporal).
	greeterRoot string
	Sel         plan.Selection

	// CurrentShell devuelve la shell de login actual del usuario.
	CurrentShell func() (string, error)
	// ChangeShell cambia la shell de login (en el sistema real, chsh).
	ChangeShell func(ctx context.Context, path string) error
	// LookPath busca un programa en el PATH.
	LookPath func(name string) (string, error)
	// InstallClaudeCode instala Claude Code para el usuario (instalador
	// oficial de Anthropic, sin root).
	InstallClaudeCode func(ctx context.Context) error
	// SystemctlUser corre systemctl --user con los argumentos dados.
	SystemctlUser func(ctx context.Context, args ...string) error
	// RefreshFonts actualiza la caché de tipografías (fc-cache).
	RefreshFonts func(ctx context.Context) error
	// Download baja un archivo (nil = HTTP real).
	Download func(ctx context.Context, url, dst string) error
	// Clone baja un repositorio de git (nil = git clone --depth 1).
	Clone func(ctx context.Context, url, dst string) error
	// CoolerControl es el daemon de los coolers (nil = el local).
	CoolerControl *fans.CoolerControl
	// Gsettings cambia preferencias de GNOME (modo oscuro, acento); nil si no hay.
	Gsettings func(ctx context.Context, args ...string) error
	// LiveTerminals cambia los colores de las terminales abiertas y dice a
	// cuántas llegó; nil = no.
	LiveTerminals func(p theme.Palette) int
	// Tmux le manda un comando al tmux que esté corriendo; nil = no.
	Tmux func(ctx context.Context, args ...string) error
	// Run corre un programa (por ejemplo claude mcp add); nil = no.
	Run func(ctx context.Context, name string, args ...string) error
	// Cactus corre un comando de cactus (por ejemplo rgb restore); nil = no.
	Cactus func(ctx context.Context, args ...string) error
}

// Step es un paso de configuración. Devuelve qué hizo, para mostrarlo.
type Step struct {
	Name string // en español, marcado con i18n.M: se muestra con i18n.T
	Run  func(ctx context.Context, e Env) ([]string, error)
}

// Steps son los pasos, en orden.
var Steps = []Step{
	{Name: i18n.M("Shell predeterminada"), Run: shellStep},
	{Name: i18n.M("Configuración de la shell"), Run: shellConfigStep},
	{Name: i18n.M("Variables de Wayland"), Run: waylandEnvStep},
	{Name: i18n.M("Flags de Wayland para apps Electron"), Run: electronStep},
	{Name: i18n.M("Modo Wayland de Android Studio"), Run: androidStudioStep},
	{Name: i18n.M("Tema"), Run: themeStep},
	{Name: "cactushell", Run: cactushellStep},
	{Name: "Niri", Run: niriStep},
	{Name: i18n.M("Apps por defecto"), Run: defaultAppsStep},
	{Name: "tmux", Run: tmuxStep},
	{Name: "Tuna", Run: tunaStep},
	{Name: i18n.M("Voz de Tuna"), Run: voiceStep},
	{Name: i18n.M("Agentes de código"), Run: agentsStep},
	{Name: i18n.M("Coolers"), Run: hardwareStep},
	{Name: i18n.M("Facecam"), Run: facecamStep},
}

// Report es el resultado de un paso.
type Report struct {
	Step    string // nombre del paso en español: se muestra con i18n.T
	Actions []string
	Err     error
}

// Run ejecuta todos los pasos. Si uno falla, sigue con los demás: cada paso
// es independiente y conviene dejar configurado todo lo posible.
func Run(ctx context.Context, e Env) []Report {
	return RunWith(ctx, e, nil)
}

// RunWith es Run avisando cuándo empieza cada paso (para la pantalla de
// progreso).
func RunWith(ctx context.Context, e Env, onStep func(name string, i, n int)) []Report {
	var out []Report
	for i, s := range Steps {
		if onStep != nil {
			onStep(i18n.T(s.Name), i, len(Steps))
		}
		acts, err := s.Run(ctx, e)
		out = append(out, Report{Step: s.Name, Actions: acts, Err: err})
	}
	return out
}

func (e Env) chosen(category string) []string { return e.Sel[category] }

func (e Env) has(category, id string) bool {
	for _, v := range e.Sel[category] {
		if v == id {
			return true
		}
	}
	return false
}

// writeFile escribe un archivo de cactus, creando las carpetas. Devuelve
// false si el contenido ya era ese.
func writeFile(path, content string) (bool, error) {
	if old, err := os.ReadFile(path); err == nil && string(old) == content {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}
	return true, os.WriteFile(path, []byte(content), 0o644)
}

// ensureLine se asegura de que un archivo del usuario contenga una línea.
// Si el archivo no existe lo crea. Con prepend la agrega al principio.
// Devuelve false si la línea ya estaba.
func ensureLine(path, line string, prepend bool) (bool, error) {
	b, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return false, err
	}
	content := string(b)
	for _, l := range strings.Split(content, "\n") {
		if strings.TrimSpace(l) == line {
			return false, nil
		}
	}
	switch {
	case content == "":
		content = line + "\n"
	case prepend:
		content = line + "\n" + content
	default:
		if !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
		content += line + "\n"
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}
	return true, os.WriteFile(path, []byte(content), 0o644)
}

// rel muestra una ruta relativa al home, como ~/.config/...
func (e Env) rel(path string) string {
	if r, err := filepath.Rel(e.Home, path); err == nil && !strings.HasPrefix(r, "..") {
		return "~/" + r
	}
	return path
}

func done(changed bool, msg, unchanged string) []string {
	if changed {
		return []string{msg}
	}
	return []string{unchanged}
}

// createIfMissing crea un archivo solo si no existe. Devuelve true si lo creó.
func createIfMissing(path, content string) (bool, error) {
	if _, err := os.Stat(path); err == nil {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}
	return true, os.WriteFile(path, []byte(content), 0o644)
}

func fileContains(path, s string) bool {
	b, err := os.ReadFile(path)
	return err == nil && strings.Contains(string(b), s)
}
