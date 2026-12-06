package desktop

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"

	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/theme"
)

// Wallpapers maneja el fondo de pantalla. Las imágenes se buscan en Dir;
// los fondos propios de cactus se generan en BuiltinDir con los colores de
// la paleta. El elegido se guarda en State para restaurarlo al iniciar Niri.
type Wallpapers struct {
	Dir        string // ~/Pictures/Wallpapers
	BuiltinDir string // ~/.local/share/cactus/wallpapers
	State      string // ~/.config/cactus/wallpaper
}

// Item es un fondo para elegir.
type Item struct {
	Path    string `json:"path"`
	Name    string `json:"name"`
	Builtin bool   `json:"builtin"`
	Current bool   `json:"current"`
}

// builtinKey identifica la versión de un fondo propio para una paleta. La
// de "Del fondo" cambia de colores, así que lleva su acento en el nombre.
func builtinKey(p theme.Palette) string {
	if p.Name == theme.FromWallpaper {
		return p.Name + "-" + strings.ToLower(strings.TrimPrefix(p.Shell.Accent, "#"))
	}
	return p.Name
}

// BuiltinPath es dónde va un fondo propio para una paleta.
func (w Wallpapers) BuiltinPath(d Design, p theme.Palette) string {
	return filepath.Join(w.BuiltinDir, "cactus-"+d.ID+"-"+builtinKey(p)+".png")
}

// builtinDesign dice si path es un fondo propio y de qué diseño.
func (w Wallpapers) builtinDesign(path string) (Design, bool) {
	if w.BuiltinDir == "" || filepath.Dir(path) != filepath.Clean(w.BuiltinDir) {
		return Design{}, false
	}
	base := filepath.Base(path)
	for _, d := range Designs {
		if strings.HasPrefix(base, "cactus-"+d.ID+"-") {
			return d, true
		}
	}
	return Design{}, false
}

// Builtins devuelve los fondos propios para la paleta, generándolos si
// todavía no existen.
func (w Wallpapers) Builtins(p theme.Palette) ([]Item, error) {
	var out []Item
	for _, d := range Designs {
		path := w.BuiltinPath(d, p)
		if _, err := os.Stat(path); err != nil {
			if err := Generate(d, p.Shell, path); err != nil {
				return out, err
			}
		}
		out = append(out, Item{Path: path, Name: d.Label, Builtin: true})
	}
	return out, nil
}

// Items devuelve los fondos propios y después los de Dir, marcando el actual.
func (w Wallpapers) Items(p theme.Palette) ([]Item, error) {
	items, err := w.Builtins(p)
	if err != nil {
		return items, err
	}
	names, err := w.List()
	if err != nil {
		return items, err
	}
	for _, n := range names {
		items = append(items, Item{Path: filepath.Join(w.Dir, n), Name: strings.TrimSuffix(n, filepath.Ext(n))})
	}
	cur := w.Current()
	for i := range items {
		items[i].Current = items[i].Path == cur
	}
	return items, nil
}

// Current devuelve el fondo elegido, o "" si no hay.
func (w Wallpapers) Current() string {
	b, err := os.ReadFile(w.State)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// FollowPalette: si el fondo actual es uno propio de cactus, lo cambia por
// el mismo diseño con los colores de la paleta nueva.
func (w Wallpapers) FollowPalette(p theme.Palette) (bool, error) {
	d, ok := w.builtinDesign(w.Current())
	if !ok {
		return false, nil
	}
	path := w.BuiltinPath(d, p)
	if path == w.Current() {
		return false, nil
	}
	if _, err := os.Stat(path); err != nil {
		if err := Generate(d, p.Shell, path); err != nil {
			return false, err
		}
	}
	if err := w.Choose(path); err != nil {
		return false, err
	}
	// Fuera de la sesión gráfica (por ejemplo, durante la instalación) se
	// guarda y se ve al iniciarla.
	if os.Getenv("WAYLAND_DISPLAY") == "" {
		return true, nil
	}
	return true, show(path)
}

var imageExt = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true}

// List devuelve las imágenes de Dir, ordenadas por nombre.
func (w Wallpapers) List() ([]string, error) {
	entries, err := os.ReadDir(w.Dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() && imageExt[strings.ToLower(filepath.Ext(e.Name()))] {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out, nil
}

// Pick abre el selector de fondos del panel de control. Si cactushell no
// está corriendo, los muestra con fuzzel.
func (w Wallpapers) Pick(ctx context.Context, p theme.Palette) error {
	if _, err := ShellIPC(ctx, "panel", "wallpaper"); err == nil {
		return nil
	}
	items, err := w.Items(p)
	if err != nil {
		return err
	}
	// Los nombres de los fondos propios se traducen solo para mostrarlos.
	label := func(it Item) string {
		if it.Builtin {
			return i18n.T(it.Name)
		}
		return it.Name
	}
	names := make([]string, len(items))
	for i, it := range items {
		names[i] = label(it)
	}
	choice, err := dmenu(ctx, i18n.T("Fondo: "), names)
	if err != nil || choice == "" {
		return err
	}
	for _, it := range items {
		if label(it) == choice {
			return w.Set(it.Path)
		}
	}
	return nil
}

// Set guarda y aplica un fondo.
func (w Wallpapers) Set(path string) error {
	if _, err := os.Stat(path); err != nil {
		return i18n.Errorf("no se encontró la imagen: %w", err)
	}
	if err := w.Choose(path); err != nil {
		return err
	}
	return show(path)
}

// Choose guarda el fondo sin mostrarlo (se ve al iniciar la sesión).
func (w Wallpapers) Choose(path string) error {
	if err := os.MkdirAll(filepath.Dir(w.State), 0o755); err != nil {
		return err
	}
	return os.WriteFile(w.State, []byte(path+"\n"), 0o644)
}

// Restore vuelve a poner el último fondo elegido. Sin fondo guardado no
// hace nada.
func (w Wallpapers) Restore() error {
	b, err := os.ReadFile(w.State)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	path := strings.TrimSpace(string(b))
	if path == "" {
		return nil
	}
	return show(path)
}

// show reemplaza el swaybg que esté corriendo por uno nuevo, independiente
// de cactus para que siga vivo cuando cactus termina. Se cambia en las pruebas.
var show = func(path string) error {
	_ = exec.Command("pkill", "-x", "swaybg").Run()
	cmd := exec.Command("swaybg", "--image", path, "--mode", "fill")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return i18n.Errorf("no se pudo iniciar swaybg: %w", err)
	}
	return cmd.Process.Release()
}
