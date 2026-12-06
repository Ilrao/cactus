// Package rgb maneja las luces con el comando de OpenRGB.
//
// cactus guarda lo elegido en ~/.config/cactus/rgb.toml y lo vuelve a
// aplicar al iniciar la sesión (`cactus rgb restore`). Con "seguir el
// tema", el color es el de acento de la paleta.
package rgb

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/oarpy/cactus/internal/i18n"
)

// Effect es un efecto de luz.
type Effect string

const (
	Static    Effect = "static"
	Breathing Effect = "breathing"
	Spectrum  Effect = "spectrum"
	Off       Effect = "off"
)

// Effects son los efectos que ofrece el panel.
var Effects = []Effect{Static, Breathing, Spectrum, Off}

// Settings es rgb.toml.
type Settings struct {
	Effect      Effect `json:"effect"`
	Color       string `json:"color"` // RRGGBB, sin #
	FollowTheme bool   `json:"followTheme"`
}

// Defaults: seguir el tema con luz fija.
var Defaults = Settings{Effect: Static, Color: "9DD59A", FollowTheme: true}

var hexColor = regexp.MustCompile(`^[0-9A-Fa-f]{6}$`)

// NormalizeColor acepta "#9dd59a" o "9DD59A" y devuelve "9DD59A".
func NormalizeColor(c string) (string, error) {
	c = strings.TrimPrefix(strings.TrimSpace(c), "#")
	if !hexColor.MatchString(c) {
		return "", i18n.Errorf("color inválido: %q (usá RRGGBB)", c)
	}
	return strings.ToUpper(c), nil
}

// Args arma los argumentos de openrgb. Sin --device, se aplica a todos los
// dispositivos. Apagar es un color negro fijo: el modo "off" no existe en
// todos los dispositivos.
func Args(s Settings) ([]string, error) {
	switch s.Effect {
	case Static, Breathing:
		c, err := NormalizeColor(s.Color)
		if err != nil {
			return nil, err
		}
		return []string{"--mode", string(s.Effect), "--color", c}, nil
	case Spectrum:
		return []string{"--mode", "spectrum cycle"}, nil
	case Off:
		return []string{"--mode", "static", "--color", "000000"}, nil
	}
	return nil, i18n.Errorf("efecto desconocido: %q", s.Effect)
}

// Load lee rgb.toml; si no existe, devuelve Defaults.
func Load(path string) Settings {
	s := Defaults
	b, err := os.ReadFile(path)
	if err != nil {
		return s
	}
	for _, l := range strings.Split(string(b), "\n") {
		k, v, ok := strings.Cut(l, "=")
		if !ok {
			continue
		}
		v = strings.Trim(strings.TrimSpace(v), `"`)
		switch strings.TrimSpace(k) {
		case "effect":
			s.Effect = Effect(v)
		case "color":
			if c, err := NormalizeColor(v); err == nil {
				s.Color = c
			}
		case "follow_theme":
			s.FollowTheme = v == "true"
		}
	}
	return s
}

// Save escribe rgb.toml.
func Save(path string, s Settings) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	body := fmt.Sprintf("# Luces RGB de cactus (las aplica OpenRGB).\neffect = %q\ncolor = %q\nfollow_theme = %t\n", s.Effect, s.Color, s.FollowTheme)
	return os.WriteFile(path, []byte(body), 0o644)
}

// Runner ejecuta openrgb; se reemplaza en las pruebas.
type Runner func(ctx context.Context, args ...string) (string, error)

// OpenRGB ejecuta el comando real. Si el servicio de OpenRGB está
// corriendo, el comando se conecta a él solo y responde rápido.
func OpenRGB(ctx context.Context, args ...string) (string, error) {
	out, err := exec.CommandContext(ctx, "openrgb", args...).CombinedOutput()
	return string(out), err
}

// Installed dice si está el comando openrgb.
func Installed() bool {
	_, err := exec.LookPath("openrgb")
	return err == nil
}

var deviceLine = regexp.MustCompile(`^(\d+): (.+)$`)

// Devices lista los nombres de los dispositivos (`openrgb --list-devices`
// escribe "0: Nombre" por cada uno).
func Devices(ctx context.Context, run Runner) ([]string, error) {
	out, err := run(ctx, "--list-devices")
	devices := []string{}
	for _, l := range strings.Split(out, "\n") {
		if m := deviceLine.FindStringSubmatch(strings.TrimSpace(l)); m != nil {
			devices = append(devices, m[2])
		}
	}
	if err != nil && len(devices) == 0 {
		return devices, fmt.Errorf("openrgb: %v", err)
	}
	return devices, nil
}

// Apply aplica s a todos los dispositivos. Los que no tienen el efecto
// pedido avisan con "Mode ... not available": eso se devuelve como aviso.
func Apply(ctx context.Context, run Runner, s Settings) (warnings []string, err error) {
	args, err := Args(s)
	if err != nil {
		return nil, err
	}
	out, runErr := run(ctx, args...)
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, "not available") || strings.HasPrefix(strings.TrimSpace(l), "Error") {
			warnings = append(warnings, strings.TrimSpace(l))
		}
	}
	if runErr != nil && len(warnings) == 0 {
		return nil, fmt.Errorf("openrgb: %v: %s", runErr, strings.TrimSpace(out))
	}
	return warnings, nil
}
