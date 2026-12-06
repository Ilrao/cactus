// Package capture saca capturas y graba la pantalla en Wayland.
//
// Las capturas las saca grim (wlr-screencopy, que Niri tiene), las
// grabaciones wf-recorder y el portapapeles es wl-copy. Lo elegido va en
// ~/.config/cactus/capture.toml. cactushell (qs.capture) dibuja el selector
// y llama a `cactus capture shot|record` con la región, la ventana o la
// pantalla elegida, en coordenadas lógicas globales de Niri.
package capture

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/oarpy/cactus/internal/i18n"
)

// Settings es capture.toml.
type Settings struct {
	// Qué hacer con una captura: "file", "clipboard" o "both".
	Action      string `json:"action"`
	ImageDir    string `json:"imageDir"`
	ImageFormat string `json:"imageFormat"` // png o jpg
	// Abrir el editor (satty) después de cada captura.
	Editor      bool   `json:"editor"`
	VideoDir    string `json:"videoDir"`
	VideoFormat string `json:"videoFormat"` // mp4, webm o mkv
	FPS         int    `json:"fps"`         // 30 o 60
	// Audio de las grabaciones: "none", "mic" o "system". wf-recorder graba
	// una sola fuente.
	Audio string `json:"audio"`
}

// Opciones válidas de cada clave (las que tienen una lista cerrada).
var (
	Actions      = []string{"file", "clipboard", "both"}
	ImageFormats = []string{"png", "jpg"}
	VideoFormats = []string{"mp4", "webm", "mkv"}
	FPSOptions   = []int{30, 60}
	AudioOptions = []string{"none", "mic", "system"}
)

// Defaults: guardar y copiar, PNG, MP4 a 60 cuadros con el micrófono. Las
// carpetas salen de las carpetas de usuario (Imágenes y Videos).
func Defaults(home string) Settings {
	return Settings{
		Action:      "both",
		ImageDir:    filepath.Join(userDir(home, "XDG_PICTURES_DIR", "Pictures"), "Capturas"),
		ImageFormat: "png",
		VideoDir:    filepath.Join(userDir(home, "XDG_VIDEOS_DIR", "Videos"), "Grabaciones"),
		VideoFormat: "mp4",
		FPS:         60,
		Audio:       "mic",
	}
}

// userDir lee una carpeta de ~/.config/user-dirs.dirs (la que escribe
// xdg-user-dirs, en el idioma del sistema: ~/Imágenes en español).
func userDir(home, key, fallback string) string {
	f, err := os.Open(filepath.Join(home, ".config", "user-dirs.dirs"))
	if err == nil {
		defer f.Close()
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			k, v, ok := strings.Cut(strings.TrimSpace(sc.Text()), "=")
			if !ok || k != key {
				continue
			}
			v = strings.Trim(v, `"`)
			v = strings.Replace(v, "$HOME", home, 1)
			if v != "" && v != home {
				return v
			}
		}
	}
	return filepath.Join(home, fallback)
}

// ConfigPath es capture.toml dentro de la carpeta de configuración.
func ConfigPath(configDir string) string {
	return filepath.Join(configDir, "cactus", "capture.toml")
}

// Load lee capture.toml; lo que falta o no es válido queda como en Defaults.
func Load(path, home string) Settings {
	s := Defaults(home)
	b, err := os.ReadFile(path)
	if err != nil {
		return s
	}
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		k, v, ok := strings.Cut(l, "=")
		if !ok {
			continue
		}
		s.set(strings.TrimSpace(k), strings.Trim(strings.TrimSpace(v), `"`), home)
	}
	return s
}

// Keys son las claves de capture.toml, en el orden en que se escriben.
var Keys = []string{"action", "image_dir", "image_format", "editor", "video_dir", "video_format", "fps", "audio"}

// Set cambia una clave y devuelve un error si el valor no es válido.
func (s *Settings) Set(key, value, home string) error {
	if !s.set(key, value, home) {
		return i18n.Errorf("valor inválido para %s: %q", key, value)
	}
	return nil
}

func (s *Settings) set(key, v, home string) bool {
	switch key {
	case "action":
		return pick(&s.Action, v, Actions)
	case "image_format":
		if v == "jpeg" {
			v = "jpg"
		}
		return pick(&s.ImageFormat, v, ImageFormats)
	case "video_format":
		return pick(&s.VideoFormat, v, VideoFormats)
	case "audio":
		return pick(&s.Audio, v, AudioOptions)
	case "editor":
		if v != "true" && v != "false" {
			return false
		}
		s.Editor = v == "true"
		return true
	case "fps":
		n, err := strconv.Atoi(v)
		for _, ok := range FPSOptions {
			if err == nil && n == ok {
				s.FPS = n
				return true
			}
		}
		return false
	case "image_dir", "video_dir":
		dir := expandHome(v, home)
		if !filepath.IsAbs(dir) {
			return false
		}
		if key == "image_dir" {
			s.ImageDir = filepath.Clean(dir)
		} else {
			s.VideoDir = filepath.Clean(dir)
		}
		return true
	}
	return false
}

func pick(dst *string, v string, options []string) bool {
	for _, o := range options {
		if v == o {
			*dst = v
			return true
		}
	}
	return false
}

func expandHome(p, home string) string {
	if p == "~" {
		return home
	}
	if strings.HasPrefix(p, "~/") {
		return filepath.Join(home, p[2:])
	}
	return p
}

// Save escribe capture.toml.
func Save(path string, s Settings) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	body := fmt.Sprintf(`# Capturas y grabaciones de cactus (Ajustes → Capturas).
action = %q
image_dir = %q
image_format = %q
editor = %t
video_dir = %q
video_format = %q
fps = %d
audio = %q
`, s.Action, s.ImageDir, s.ImageFormat, s.Editor, s.VideoDir, s.VideoFormat, s.FPS, s.Audio)
	return os.WriteFile(path, []byte(body), 0o644)
}

// Target es lo que se captura: una región o ventana (Geometry, en
// coordenadas lógicas globales) o una pantalla entera (Output).
type Target struct {
	Geometry string
	Output   string
}

// Geometry arma la geometría que entienden grim, slurp y wf-recorder.
func Geometry(x, y, w, h int) string {
	return fmt.Sprintf("%d,%d %dx%d", x, y, w, h)
}

// ParseGeometry revisa una geometría "X,Y WxH" con tamaño positivo.
func ParseGeometry(g string) (x, y, w, h int, err error) {
	if _, err = fmt.Sscanf(strings.TrimSpace(g), "%d,%d %dx%d", &x, &y, &w, &h); err != nil || w <= 0 || h <= 0 {
		return 0, 0, 0, 0, i18n.Errorf("geometría inválida: %q (usá \"X,Y ANCHOxALTO\")", g)
	}
	return x, y, w, h, nil
}

func (t Target) validate() error {
	switch {
	case t.Geometry != "" && t.Output != "":
		return i18n.New("elegí una región o una pantalla, no las dos")
	case t.Geometry != "":
		_, _, _, _, err := ParseGeometry(t.Geometry)
		return err
	case t.Output != "":
		if strings.ContainsAny(t.Output, " \t\n") {
			return i18n.Errorf("pantalla inválida: %q", t.Output)
		}
		return nil
	}
	return i18n.New("falta qué capturar (--geometry o --output)")
}

// FileName es el nombre de una captura ("captura") o grabación
// ("grabacion") sacada en ese momento.
func FileName(prefix string, now time.Time, ext string) string {
	return prefix + "-" + now.Format("2006-01-02-15-04-05") + "." + ext
}

// ShotArgs son los argumentos de grim para guardar la captura en file.
func ShotArgs(t Target, file, format string, cursor bool) []string {
	args := []string{}
	if format == "jpg" {
		args = append(args, "-t", "jpeg", "-q", "92")
	} else {
		args = append(args, "-t", "png")
	}
	if cursor {
		args = append(args, "-c")
	}
	if t.Output != "" {
		args = append(args, "-o", t.Output)
	} else {
		args = append(args, "-g", t.Geometry)
	}
	return append(args, file)
}

// RecordArgs son los argumentos de wf-recorder. audioDevice es la fuente
// de PulseAudio/PipeWire ("" sin audio; "default" el micrófono).
func RecordArgs(t Target, file string, s Settings, audioDevice string) []string {
	args := []string{"-y", "-f", file, "-r", strconv.Itoa(s.FPS)}
	if t.Output != "" {
		args = append(args, "-o", t.Output)
	} else {
		args = append(args, "-g", t.Geometry)
	}
	if s.VideoFormat == "webm" {
		args = append(args, "-c", "libvpx-vp9")
		if audioDevice != "" {
			args = append(args, "-C", "libopus")
		}
	}
	if audioDevice == "default" {
		args = append(args, "--audio")
	} else if audioDevice != "" {
		args = append(args, "--audio="+audioDevice)
	}
	return args
}
