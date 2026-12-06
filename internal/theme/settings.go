package theme

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/oarpy/cactus/internal/i18n"
)

// Settings es ~/.config/cactus/theme.toml.
type Settings struct {
	Style   Style  `json:"style"`
	Palette string `json:"palette"`
	// A qué más se aplica el tema, además de la shell y Niri.
	ApplyTerminal bool `json:"applyTerminal"`
	ApplyApps     bool `json:"applyApps"` // apps GTK: modo oscuro o claro y color de acento
	ApplyRGB      bool `json:"applyRGB"`
	// ApplyGreeter: la pantalla de inicio sigue al tema (sin contraseña
	// una vez que greeter.Install le dio al usuario sus archivos de tema).
	ApplyGreeter bool `json:"applyGreeter"`
}

// DefaultSettings: Material 3 Expressive con Cactus noche, aplicado a todo.
func DefaultSettings() Settings {
	return Settings{Style: MaterialExpressive, Palette: "cactus-noche", ApplyTerminal: true, ApplyApps: true, ApplyRGB: true, ApplyGreeter: true}
}

// LoadSettings lee theme.toml. Si no existe devuelve los valores por
// defecto; ok dice si existía.
func LoadSettings(path string) (s Settings, ok bool) {
	s = DefaultSettings()
	b, err := os.ReadFile(path)
	if err != nil {
		return s, false
	}
	s.Palette = ""
	for _, l := range strings.Split(string(b), "\n") {
		k, v, found := strings.Cut(l, "=")
		if !found {
			continue
		}
		v = strings.Trim(strings.TrimSpace(v), `"`)
		switch strings.TrimSpace(k) {
		case "style":
			s.Style = Style(v)
		case "palette":
			s.Palette = v
		case "apply_terminal":
			s.ApplyTerminal = v != "false"
		case "apply_apps":
			s.ApplyApps = v != "false"
		case "apply_greeter":
			s.ApplyGreeter = v != "false"
		case "apply_rgb":
			s.ApplyRGB = v != "false"
		}
	}
	if s.Palette == "" {
		s.Palette = DefaultPalette(s.Style).Name
	}
	return s, true
}

// Valid revisa estilo y paleta.
func (s Settings) Valid() error {
	known := false
	for _, st := range Styles {
		known = known || st == s.Style
	}
	if !known {
		return i18n.Errorf("estilo desconocido: %q", s.Style)
	}
	if _, ok := Palettes[s.Palette]; !ok && s.Palette != FromWallpaper {
		return i18n.Errorf("paleta desconocida: %q", s.Palette)
	}
	return nil
}

// Save escribe theme.toml.
func (s Settings) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	body := fmt.Sprintf("# Tema de cactus. Lo lee cactushell; se cambia en el panel de control (Temas).\nstyle = %q\npalette = %q\napply_terminal = %t\napply_apps = %t\napply_rgb = %t\napply_greeter = %t\n",
		s.Style, s.Palette, s.ApplyTerminal, s.ApplyApps, s.ApplyRGB, s.ApplyGreeter)
	return os.WriteFile(path, []byte(body), 0o644)
}

// ResolvedPath es palette.json, al lado de theme.toml: la paleta ya
// resuelta (con la de "Del fondo" calculada), que lee cactushell.
func ResolvedPath(themePath string) string {
	return filepath.Join(filepath.Dir(themePath), "palette.json")
}

// Resolve devuelve la paleta de s. La de "Del fondo" se lee de palette.json.
func Resolve(themePath string, s Settings) Palette {
	if p, ok := Palettes[s.Palette]; ok {
		return p
	}
	if s.Palette == FromWallpaper {
		var p Palette
		if b, err := os.ReadFile(ResolvedPath(themePath)); err == nil && json.Unmarshal(b, &p) == nil && p.Name == FromWallpaper {
			return p
		}
	}
	return DefaultPalette(s.Style)
}

// SaveResolved escribe palette.json.
func SaveResolved(themePath string, p Palette) error {
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(ResolvedPath(themePath), append(b, '\n'), 0o644)
}

// Current lee el tema guardado en theme.toml. Si no existe, devuelve el
// tema por defecto.
func Current(path string) (Style, Palette) {
	s, _ := LoadSettings(path)
	return s.Style, Resolve(path, s)
}
