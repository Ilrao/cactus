package setup

import (
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/system"
	"github.com/oarpy/cactus/shell"
	"golang.org/x/sys/unix"
)

// pinnedApp es una app fijada en el dock: el id de su .desktop y su nombre
// visible, que cactushell usa si el id no aparece.
type pinnedApp struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// desktopIDs traduce las opciones del instalador a los .desktop de cada app.
var desktopIDs = map[string]pinnedApp{
	"ghostty":        {"com.mitchellh.ghostty", "Ghostty"},
	"foot":           {"foot", "Foot"},
	"kitty":          {"kitty", "kitty"},
	"alacritty":      {"Alacritty", "Alacritty"},
	"zen":            {"zen", "Zen Browser"},
	"firefox":        {"firefox", "Firefox"},
	"brave":          {"brave-browser", "Brave"},
	"nautilus":       {"org.gnome.Nautilus", "Archivos"},
	"ski":            {"ski", "Ski"},
	"thunar":         {"thunar", "Thunar"},
	"code":           {"code-oss", "Code - OSS"},
	"zed":            {"dev.zed.Zed", "Zed"},
	"android-studio": {"android-studio", "Android Studio"},
}

// shellConfig es ~/.config/cactus/shell.json.
type shellConfig struct {
	Pinned    []pinnedApp `json:"pinned"`
	Cactus    string      `json:"cactus"`
	Tuna      []string    `json:"tuna"`
	TunaChat  []string    `json:"tunaChat"`
	TunaVoice []string    `json:"tunaVoice"`
	// Tool es cactus en la terminal flotante; el panel le suma los argumentos.
	Tool []string `json:"tool"`
	// LockAfterMinutes es el tiempo sin uso hasta bloquear la pantalla; 0 no bloquea.
	LockAfterMinutes int `json:"lockAfterMinutes"`
	// DockMode: "always", "auto" (aparece con el mouse en el borde) o "hidden".
	DockMode string `json:"dockMode"`
	// DockSize: "small", "medium" o "large".
	DockSize string `json:"dockSize"`
	// Animations: transiciones de la shell.
	Animations bool `json:"animations"`
	// Language es el idioma de la interfaz (system.UILanguages): el que se
	// eligió al instalar y después el de Ajustes → Idioma.
	Language string `json:"language"`
	// Bar es lo elegido en Ajustes → Barra (posición, estilo, módulos y sus
	// opciones). Lo arma y lo valida la shell; setup solo lo conserva.
	Bar json.RawMessage `json:"bar,omitempty"`
}

// defaultLockAfterMinutes es el bloqueo por inactividad si el usuario no eligió otro.
const defaultLockAfterMinutes = 10

func shellConfigFor(e Env) shellConfig {
	cfg := shellConfig{}
	for _, cat := range []string{"terminal", "browser", "files", "ide"} {
		for _, id := range e.chosen(cat) {
			if app, ok := desktopIDs[id]; ok {
				cfg.Pinned = append(cfg.Pinned, app)
			}
		}
	}
	term := first(e.chosen("terminal"))
	if term == "" {
		term = "foot"
	}
	bin := e.CactusBin
	if bin == "" {
		bin = "cactus"
	}
	cfg.Cactus = bin
	cfg.Tuna = inTerminalApp(term, TunaAppID, bin, "tuna")
	cfg.TunaChat = inTerminalApp(term, TunaAppID, bin, "tuna", "chat")
	cfg.TunaVoice = inTerminalApp(term, TunaAppID, bin, "tuna", "voice")
	cfg.Tool = inTerminalApp(term, ToolAppID, bin)
	cfg.LockAfterMinutes = defaultLockAfterMinutes
	cfg.DockMode, cfg.DockSize, cfg.Animations = "always", "medium", true
	cfg.Language = e.uiLanguage()
	return cfg
}

// uiLanguage es el idioma de la interfaz: el elegido en la instalación
// limpia (categoría language de la selección) o, sobre un sistema que ya
// existía, el de su LANG.
func (e Env) uiLanguage() string {
	if l := first(e.chosen("language")); l != "" {
		return system.UILanguage(l)
	}
	return system.UILanguage(e.Lang)
}

// keepUserSettings conserva lo que el usuario eligió en Ajustes y quedó en
// shell.json: los minutos hasta el bloqueo, el dock, las animaciones, el
// idioma y la barra.
func keepUserSettings(path string, cfg *shellConfig) {
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var old struct {
		LockAfterMinutes *int            `json:"lockAfterMinutes"`
		DockMode         string          `json:"dockMode"`
		DockSize         string          `json:"dockSize"`
		Animations       *bool           `json:"animations"`
		Language         string          `json:"language"`
		Bar              json.RawMessage `json:"bar"`
	}
	if json.Unmarshal(b, &old) != nil {
		return
	}
	if old.LockAfterMinutes != nil && *old.LockAfterMinutes >= 0 {
		cfg.LockAfterMinutes = *old.LockAfterMinutes
	}
	if slices.Contains([]string{"always", "auto", "hidden"}, old.DockMode) {
		cfg.DockMode = old.DockMode
	}
	if slices.Contains([]string{"small", "medium", "large"}, old.DockSize) {
		cfg.DockSize = old.DockSize
	}
	if old.Animations != nil {
		cfg.Animations = *old.Animations
	}
	if slices.Contains(system.UILanguages, old.Language) {
		cfg.Language = old.Language
	}
	if len(old.Bar) > 0 && old.Bar[0] == '{' {
		cfg.Bar = old.Bar
	}
}

// Tipografías del diseño (Google Fonts, licencia OFL) y los íconos
// (Material Symbols de Google, licencia Apache 2.0).
var ShellFonts = [][2]string{
	{"https://raw.githubusercontent.com/google/fonts/main/ofl/robotoflex/RobotoFlex%5BGRAD%2Copsz%2Cslnt%2Cwdth%2Cwght%5D.ttf", "RobotoFlex.ttf"},
	{"https://raw.githubusercontent.com/google/fonts/main/ofl/vt323/VT323-Regular.ttf", "VT323-Regular.ttf"},
	{"https://raw.githubusercontent.com/google/fonts/main/ofl/pressstart2p/PressStart2P-Regular.ttf", "PressStart2P-Regular.ttf"},
	// Bento (Space Grotesk e Inter) y Neobrutalismo (Archivo Black y Space Grotesk).
	{"https://raw.githubusercontent.com/google/fonts/main/ofl/spacegrotesk/SpaceGrotesk%5Bwght%5D.ttf", "SpaceGrotesk.ttf"},
	{"https://raw.githubusercontent.com/google/fonts/main/ofl/inter/Inter%5Bopsz%2Cwght%5D.ttf", "Inter.ttf"},
	{"https://raw.githubusercontent.com/google/fonts/main/ofl/archivoblack/ArchivoBlack-Regular.ttf", "ArchivoBlack-Regular.ttf"},
	{"https://raw.githubusercontent.com/google/material-design-icons/master/variablefont/MaterialSymbolsRounded%5BFILL%2CGRAD%2Copsz%2Cwght%5D.ttf", "MaterialSymbolsRounded.ttf"},
	{"https://raw.githubusercontent.com/google/material-design-icons/master/variablefont/MaterialSymbolsSharp%5BFILL%2CGRAD%2Copsz%2Cwght%5D.ttf", "MaterialSymbolsSharp.ttf"},
}

// cactushellStep instala cactushell: copia sus archivos, escribe shell.json y
// baja las tipografías que falten.
func cactushellStep(ctx context.Context, e Env) ([]string, error) {
	dir := filepath.Join(e.ConfigDir, "quickshell", "cactus")
	if err := installShellFiles(dir); err != nil {
		return nil, err
	}
	out := []string{i18n.Tf("cactushell en %s", e.rel(dir))}

	cfgPath := filepath.Join(e.ConfigDir, "cactus", "shell.json")
	cfg := shellConfigFor(e)
	keepUserSettings(cfgPath, &cfg)
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return out, err
	}
	if _, err := writeFile(cfgPath, string(b)+"\n"); err != nil {
		return out, err
	}
	out = append(out, i18n.Tf("Apps del dock en %s", e.rel(cfgPath)))

	download := e.Download
	if download == nil {
		download = Download
	}
	fontDir := filepath.Join(e.DataDir, "fonts", "cactus")
	added := 0
	for _, f := range ShellFonts {
		dst := filepath.Join(fontDir, f[1])
		if _, err := os.Stat(dst); err == nil {
			continue
		}
		if err := download(ctx, f[0], dst); err != nil {
			return out, err
		}
		added++
	}
	if added > 0 {
		if e.RefreshFonts != nil {
			_ = e.RefreshFonts(ctx)
		}
		out = append(out, i18n.Tf("Tipografías de cactushell en %s", e.rel(fontDir)))
	}
	return out, nil
}

// installShellFiles deja en dir los archivos de cactushell de una sola vez.
// Quickshell vigila la carpeta y se recarga con el primer cambio: si se
// borrara y se copiara archivo por archivo, podría cargar una carpeta a
// medias (por ejemplo AuthDialog.qml sin PolkitState.qml) y quedarse con
// esa. Por eso se arma al lado y se intercambia con la vieja en un solo
// paso. Si ya estaba igual, no se toca (y la shell no se recarga).
func installShellFiles(dir string) error {
	parent := filepath.Dir(dir)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(parent, ".cactus-new-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := os.Chmod(tmp, 0o755); err != nil {
		return err
	}
	err = fs.WalkDir(shell.Files, "cactus", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) == ".go" {
			return err
		}
		b, err := shell.Files.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel("cactus", path)
		_, err = writeFile(filepath.Join(tmp, rel), string(b))
		return err
	})
	if err != nil {
		return err
	}
	if sameTree(tmp, dir) {
		return nil
	}
	return swapDir(tmp, dir)
}

// swapDir pone la carpeta tmp en lugar de dir. Con RENAME_EXCHANGE las dos
// se intercambian a la vez (la vieja queda en tmp, que después se borra);
// si el sistema de archivos no lo permite, se aparta la vieja y se mueve
// la nueva.
func swapDir(tmp, dir string) error {
	if _, err := os.Lstat(dir); os.IsNotExist(err) {
		return os.Rename(tmp, dir)
	}
	if err := unix.Renameat2(unix.AT_FDCWD, tmp, unix.AT_FDCWD, dir, unix.RENAME_EXCHANGE); err == nil {
		return nil
	}
	old := tmp + ".old"
	if err := os.Rename(dir, old); err != nil {
		return err
	}
	if err := os.Rename(tmp, dir); err != nil {
		os.Rename(old, dir)
		return err
	}
	return os.RemoveAll(old)
}

// sameTree dice si las dos carpetas tienen los mismos archivos con el mismo
// contenido.
func sameTree(a, b string) bool {
	read := func(root string) map[string][]byte {
		files := map[string][]byte{}
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(root, path)
			files[rel] = data
			return nil
		})
		if err != nil {
			return nil
		}
		return files
	}
	fa, fb := read(a), read(b)
	if fa == nil || fb == nil || len(fa) != len(fb) {
		return false
	}
	for k, v := range fa {
		if w, ok := fb[k]; !ok || !bytes.Equal(v, w) {
			return false
		}
	}
	return true
}
