// Package display maneja los monitores con Niri: lee su estado con
// `niri msg --json outputs`, aplica cambios con `niri msg output` y los
// guarda en ~/.config/niri/cactus-outputs.kdl (lo incluye cactus.kdl), así
// quedan al reiniciar.
package display

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/oarpy/cactus/internal/i18n"
)

// Mode es un modo del monitor; Refresh en milihertz, como lo da Niri.
type Mode struct {
	Width     int  `json:"width"`
	Height    int  `json:"height"`
	Refresh   int  `json:"refresh_rate"`
	Preferred bool `json:"is_preferred"`
}

// String es el modo como lo escriben la config y `niri msg output`.
func (m Mode) String() string {
	return fmt.Sprintf("%dx%d@%s", m.Width, m.Height, strconv.FormatFloat(float64(m.Refresh)/1000, 'f', 3, 64))
}

// Logical es la parte del monitor en el escritorio.
type Logical struct {
	X         int     `json:"x"`
	Y         int     `json:"y"`
	Width     int     `json:"width"`
	Height    int     `json:"height"`
	Scale     float64 `json:"scale"`
	Transform string  `json:"transform"`
}

// niriOutput es lo que devuelve `niri msg --json outputs` por monitor.
type niriOutput struct {
	Name         string   `json:"name"`
	Make         string   `json:"make"`
	Model        string   `json:"model"`
	PhysicalSize []int    `json:"physical_size"`
	Modes        []Mode   `json:"modes"`
	CurrentMode  *int     `json:"current_mode"`
	VRRSupported bool     `json:"vrr_supported"`
	VRREnabled   bool     `json:"vrr_enabled"`
	Logical      *Logical `json:"logical"`
	MaxBpc       *int     `json:"max_bpc"`
}

// Output es un monitor con todo lo que muestra el panel.
type Output struct {
	Name         string   `json:"name"`
	Title        string   `json:"title"`
	Inches       float64  `json:"inches"`
	Modes        []Mode   `json:"modes"`
	Current      int      `json:"current"` // -1 si está apagado
	CurrentMode  string   `json:"currentMode"`
	VRRSupported bool     `json:"vrrSupported"`
	VRREnabled   bool     `json:"vrrEnabled"`
	Logical      *Logical `json:"logical"`
	// BpcSupported: esta versión de Niri deja elegir los bits por color.
	BpcSupported bool     `json:"bpcSupported"`
	MaxBpc       int      `json:"maxBpc"`
	HDR          HDR      `json:"hdr"`
	Saved        Settings `json:"saved"`
	// Overridden: config.kdl ya configura este monitor y eso tiene prioridad.
	Overridden bool `json:"overridden"`
}

// Settings es lo que cactus guarda de un monitor. Los campos vacíos no se
// escriben: Niri decide.
type Settings struct {
	Mode      string    `json:"mode,omitempty"`
	Scale     float64   `json:"scale,omitempty"`
	Transform string    `json:"transform,omitempty"`
	VRR       string    `json:"vrr,omitempty"` // on, on-demand u off
	MaxBpc    int       `json:"maxBpc,omitempty"`
	Position  *Position `json:"position,omitempty"`
	Off       bool      `json:"off,omitempty"`
}

// Position en coordenadas lógicas.
type Position struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// Manager junta las rutas y los comandos; se cambian en las pruebas.
type Manager struct {
	StatePath  string // ~/.config/cactus/display.json
	KDLPath    string // ~/.config/niri/cactus-outputs.kdl
	UserConfig string // ~/.config/niri/config.kdl
	DRMRoot    string // /sys/class/drm
	Niri       func(ctx context.Context, args ...string) ([]byte, error)
}

// New usa las rutas reales.
func New(configDir string) Manager {
	return Manager{
		StatePath:  filepath.Join(configDir, "cactus", "display.json"),
		KDLPath:    filepath.Join(configDir, "niri", "cactus-outputs.kdl"),
		UserConfig: filepath.Join(configDir, "niri", "config.kdl"),
		DRMRoot:    "/sys/class/drm",
		Niri: func(ctx context.Context, args ...string) ([]byte, error) {
			out, err := exec.CommandContext(ctx, "niri", append([]string{"msg"}, args...)...).CombinedOutput()
			if err != nil {
				return out, fmt.Errorf("niri msg %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
			}
			return out, nil
		},
	}
}

// Load lee lo guardado.
func (m Manager) Load() map[string]Settings {
	saved := map[string]Settings{}
	if b, err := os.ReadFile(m.StatePath); err == nil {
		json.Unmarshal(b, &saved)
	}
	return saved
}

// Status consulta a Niri y suma EDID, lo guardado y los avisos.
func (m Manager) Status(ctx context.Context) ([]Output, error) {
	raw, err := m.Niri(ctx, "--json", "outputs")
	if err != nil {
		return nil, err
	}
	var outs map[string]niriOutput
	if err := json.Unmarshal(raw, &outs); err != nil {
		return nil, i18n.Errorf("respuesta de Niri: %v", err)
	}
	// Las versiones de Niri que no saben de max-bpc no traen ese campo.
	var keys map[string]map[string]json.RawMessage
	json.Unmarshal(raw, &keys)

	saved := m.Load()
	user := m.userOutputs()
	list := []Output{}
	for name, o := range outs {
		out := Output{
			Name:         name,
			Title:        title(o),
			Inches:       inches(o.PhysicalSize),
			Modes:        o.Modes,
			Current:      -1,
			VRRSupported: o.VRRSupported,
			VRREnabled:   o.VRREnabled,
			Logical:      o.Logical,
			HDR:          m.hdr(name),
			Saved:        saved[name],
			Overridden:   user[name],
		}
		if out.Modes == nil {
			out.Modes = []Mode{}
		}
		if o.CurrentMode != nil && *o.CurrentMode < len(o.Modes) {
			out.Current = *o.CurrentMode
			out.CurrentMode = o.Modes[*o.CurrentMode].String()
		}
		if _, ok := keys[name]["max_bpc"]; ok {
			out.BpcSupported = true
			if o.MaxBpc != nil {
				out.MaxBpc = *o.MaxBpc
			}
		}
		list = append(list, out)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	return list, nil
}

func title(o niriOutput) string {
	var parts []string
	for _, p := range []string{o.Make, o.Model} {
		if p != "" && p != "Unknown" {
			parts = append(parts, p)
		}
	}
	if len(parts) == 0 {
		return o.Name
	}
	return strings.Join(parts, " ")
}

// inches calcula la diagonal en pulgadas a partir del tamaño en mm.
func inches(size []int) float64 {
	if len(size) != 2 || size[0] == 0 || size[1] == 0 {
		return 0
	}
	d := math.Hypot(float64(size[0]), float64(size[1])) / 25.4
	return math.Round(d*10) / 10
}

func (m Manager) hdr(name string) HDR {
	paths, _ := filepath.Glob(filepath.Join(m.DRMRoot, "card*-"+name, "edid"))
	for _, p := range paths {
		if b, err := os.ReadFile(p); err == nil && len(b) >= 256 {
			return ParseHDR(b)
		}
	}
	return HDR{Formats: []string{}}
}

var userOutputLine = regexp.MustCompile(`(?m)^\s*output\s+"([^"]+)"`)

// userOutputs devuelve los monitores que config.kdl configura por su
// cuenta. En Niri gana el primer bloque output de cada monitor, y el de
// config.kdl está antes que el include de cactus.
func (m Manager) userOutputs() map[string]bool {
	found := map[string]bool{}
	b, err := os.ReadFile(m.UserConfig)
	if err != nil {
		return found
	}
	for _, match := range userOutputLine.FindAllStringSubmatch(string(b), -1) {
		found[match[1]] = true
	}
	return found
}

// Transforms válidos para Niri.
var Transforms = []string{"normal", "90", "180", "270", "flipped", "flipped-90", "flipped-180", "flipped-270"}

var modePattern = regexp.MustCompile(`^\d+x\d+(@\d+(\.\d+)?)?$`)
var positionPattern = regexp.MustCompile(`^-?\d+,-?\d+$`)

// apply valida el cambio, lo suma a s y devuelve los argumentos de
// `niri msg output <nombre>`.
func apply(s *Settings, key, value string) ([]string, error) {
	switch key {
	case "mode":
		if value == "auto" {
			s.Mode = ""
			return []string{"mode", "auto"}, nil
		}
		if !modePattern.MatchString(value) {
			return nil, i18n.Errorf("modo inválido: %q (usá ANCHOxALTO@HZ)", value)
		}
		s.Mode = value
		return []string{"mode", value}, nil
	case "scale":
		if value == "auto" {
			s.Scale = 0
			return []string{"scale", "auto"}, nil
		}
		f, err := strconv.ParseFloat(value, 64)
		if err != nil || f < 0.5 || f > 4 {
			return nil, i18n.Errorf("escala inválida: %q (entre 0.5 y 4)", value)
		}
		s.Scale = f
		return []string{"scale", strconv.FormatFloat(f, 'f', -1, 64)}, nil
	case "transform":
		for _, t := range Transforms {
			if t == value {
				s.Transform = value
				if value == "normal" {
					s.Transform = ""
				}
				return []string{"transform", value}, nil
			}
		}
		return nil, i18n.Errorf("rotación inválida: %q", value)
	case "vrr":
		switch value {
		case "on":
			s.VRR = "on"
			return []string{"vrr", "on"}, nil
		case "on-demand":
			s.VRR = "on-demand"
			return []string{"vrr", "on", "--on-demand"}, nil
		case "off":
			s.VRR = ""
			return []string{"vrr", "off"}, nil
		}
		return nil, i18n.Errorf("VRR inválido: %q (on, on-demand u off)", value)
	case "bpc":
		switch value {
		case "6", "8", "10", "12", "14", "16":
			s.MaxBpc, _ = strconv.Atoi(value)
			return []string{"max-bpc", value}, nil
		}
		return nil, i18n.Errorf("bits por color inválidos: %q", value)
	case "position":
		if value == "auto" {
			s.Position = nil
			return []string{"position", "auto"}, nil
		}
		if !positionPattern.MatchString(value) {
			return nil, i18n.Errorf("posición inválida: %q (usá X,Y)", value)
		}
		x, y, _ := strings.Cut(value, ",")
		xi, _ := strconv.Atoi(x)
		yi, _ := strconv.Atoi(y)
		s.Position = &Position{X: xi, Y: yi}
		return []string{"position", "set", x, y}, nil
	case "power":
		switch value {
		case "on":
			s.Off = false
			return []string{"on"}, nil
		case "off":
			s.Off = true
			return []string{"off"}, nil
		}
		return nil, i18n.New("usá on u off")
	}
	return nil, i18n.Errorf("opción desconocida: %q (mode, scale, transform, vrr, bpc, position, power)", key)
}

// Set aplica un cambio ahora y lo guarda.
func (m Manager) Set(ctx context.Context, name, key, value string) error {
	saved := m.Load()
	s := saved[name]
	args, err := apply(&s, key, value)
	if err != nil {
		return err
	}
	if key == "power" && value == "off" {
		if err := m.refuseLastOutput(ctx, name); err != nil {
			return err
		}
	}
	if s == (Settings{}) {
		delete(saved, name)
	} else {
		saved[name] = s
	}
	if _, err := m.Niri(ctx, append([]string{"output", name}, args...)...); err != nil {
		return err
	}
	return m.Save(saved)
}

// refuseLastOutput no deja apagar el único monitor prendido.
func (m Manager) refuseLastOutput(ctx context.Context, name string) error {
	outs, err := m.Status(ctx)
	if err != nil {
		return err
	}
	on := 0
	for _, o := range outs {
		if o.Name != name && o.Current >= 0 {
			on++
		}
	}
	if on == 0 {
		return i18n.Errorf("%s es el único monitor prendido: apagarlo dejaría la pantalla en negro", name)
	}
	return nil
}

// Reset borra lo guardado de un monitor (Niri vuelve a decidir al recargar).
func (m Manager) Reset(name string) error {
	saved := m.Load()
	delete(saved, name)
	return m.Save(saved)
}

// Save escribe display.json y cactus-outputs.kdl.
func (m Manager) Save(saved map[string]Settings) error {
	b, err := json.MarshalIndent(saved, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(m.StatePath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(m.StatePath, append(b, '\n'), 0o644); err != nil {
		return err
	}
	return m.WriteKDL(saved)
}

// WriteKDL escribe cactus-outputs.kdl (siempre existe: cactus.kdl lo incluye).
func (m Manager) WriteKDL(saved map[string]Settings) error {
	if err := os.MkdirAll(filepath.Dir(m.KDLPath), 0o755); err != nil {
		return err
	}
	return os.WriteFile(m.KDLPath, []byte(KDL(saved)), 0o644)
}

// KDL arma los bloques output de Niri.
func KDL(saved map[string]Settings) string {
	var b strings.Builder
	b.WriteString("// Generado por cactus desde el panel de control (Pantalla).\n")
	b.WriteString("// Se regenera con cada cambio: para fijar algo a mano, usá config.kdl.\n")
	names := make([]string, 0, len(saved))
	for n := range saved {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		s := saved[n]
		fmt.Fprintf(&b, "\noutput %q {\n", n)
		if s.Off {
			b.WriteString("    off\n")
		}
		if s.Mode != "" {
			fmt.Fprintf(&b, "    mode %q\n", s.Mode)
		}
		if s.Scale != 0 {
			fmt.Fprintf(&b, "    scale %s\n", strconv.FormatFloat(s.Scale, 'f', -1, 64))
		}
		if s.Transform != "" {
			fmt.Fprintf(&b, "    transform %q\n", s.Transform)
		}
		if s.Position != nil {
			fmt.Fprintf(&b, "    position x=%d y=%d\n", s.Position.X, s.Position.Y)
		}
		switch s.VRR {
		case "on":
			b.WriteString("    variable-refresh-rate\n")
		case "on-demand":
			b.WriteString("    variable-refresh-rate on-demand=true\n")
		}
		if s.MaxBpc != 0 {
			fmt.Fprintf(&b, "    max-bpc %d\n", s.MaxBpc)
		}
		b.WriteString("}\n")
	}
	return b.String()
}
