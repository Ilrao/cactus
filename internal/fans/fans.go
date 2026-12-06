// Package fans lee temperaturas y ventiladores y cambia el modo de
// ventilación.
//
// Si coolercontrold está corriendo y cactus tiene un token suyo, usa su API
// (http://localhost:11987): temperaturas, ventiladores y los modos que el
// usuario armó en CoolerControl. Si no, lee los sensores del kernel
// (/sys/class/hwmon) y solo muestra.
package fans

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/oarpy/cactus/internal/i18n"
)

// Kind agrupa las temperaturas para las tarjetas del panel.
type Kind string

const (
	KindCPU    Kind = "cpu"
	KindGPU    Kind = "gpu"
	KindLiquid Kind = "liquid"
	KindDisk   Kind = "disk"
	KindOther  Kind = "other"
)

// Temp es una temperatura en grados Celsius.
type Temp struct {
	Device string  `json:"device"`
	Label  string  `json:"label"`
	Kind   Kind    `json:"kind"`
	C      float64 `json:"c"`
}

// Fan es un ventilador o una bomba. Duty es el porcentaje (-1 si no se sabe).
type Fan struct {
	Device string  `json:"device"`
	Label  string  `json:"label"`
	RPM    int     `json:"rpm"`
	Duty   float64 `json:"duty"`
}

// Mode es un modo de CoolerControl (un conjunto de curvas guardado).
type Mode struct {
	UID  string `json:"uid"`
	Name string `json:"name"`
}

// Status es lo que muestra el panel.
type Status struct {
	// Source es "coolercontrol" o "hwmon".
	Source string `json:"source"`
	// Daemon dice si coolercontrold está corriendo.
	Daemon bool `json:"daemon"`
	// NeedsToken: el daemon corre pero cactus todavía no tiene acceso.
	NeedsToken bool   `json:"needsToken"`
	Temps      []Temp `json:"temps"`
	Fans       []Fan  `json:"fans"`
	Modes      []Mode `json:"modes"`
	ActiveMode string `json:"activeMode"`
	Error      string `json:"error,omitempty"`
}

// Reader junta todo; los campos se pueden cambiar en las pruebas.
type Reader struct {
	CC        *CoolerControl
	HwmonRoot string
}

// NewReader usa el daemon local y el token guardado en tokenPath.
func NewReader(tokenPath string) Reader {
	return Reader{CC: NewCoolerControl(tokenPath), HwmonRoot: "/sys/class/hwmon"}
}

// Read devuelve el estado: de CoolerControl si se puede, si no de hwmon.
func (r Reader) Read(ctx context.Context) Status {
	st := Status{Temps: []Temp{}, Fans: []Fan{}, Modes: []Mode{}}
	if r.CC != nil && r.CC.Running(ctx) {
		st.Daemon = true
		if r.CC.Token() == "" {
			st.NeedsToken = true
		} else if cc, err := r.CC.Status(ctx); err == nil {
			cc.Daemon = true
			return cc
		} else {
			st.Error = err.Error()
			st.NeedsToken = err == ErrUnauthorized
		}
	}
	st.Source = "hwmon"
	st.Temps, st.Fans = readHwmon(r.HwmonRoot)
	return st
}

// Chips de hwmon conocidos.
var hwmonKinds = map[string]Kind{
	"coretemp": KindCPU, "k10temp": KindCPU, "zenpower": KindCPU, "cpu_thermal": KindCPU,
	"amdgpu": KindGPU, "nouveau": KindGPU, "i915": KindGPU, "xe": KindGPU,
	"nvme": KindDisk, "drivetemp": KindDisk,
}

var hwmonNames = map[Kind]string{KindCPU: "CPU", KindGPU: "GPU", KindDisk: i18n.M("Disco")}

func readFile(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// readHwmon lee temp*_input (milésimas de grado) y fan*_input (rpm), con
// pwm* (0-255) como porcentaje si existe.
func readHwmon(root string) ([]Temp, []Fan) {
	temps, fans := []Temp{}, []Fan{}
	dirs, _ := filepath.Glob(filepath.Join(root, "hwmon*"))
	sort.Strings(dirs)
	for _, dir := range dirs {
		chip := readFile(filepath.Join(dir, "name"))
		kind, ok := hwmonKinds[chip]
		if !ok {
			kind = KindOther
		}
		device := i18n.T(hwmonNames[kind])
		if device == "" {
			device = chip
		}

		inputs, _ := filepath.Glob(filepath.Join(dir, "temp*_input"))
		sort.Slice(inputs, func(i, j int) bool { return sensorIndex(inputs[i]) < sensorIndex(inputs[j]) })
		for _, in := range inputs {
			v, err := strconv.ParseFloat(readFile(in), 64)
			if err != nil || v <= 0 {
				continue
			}
			label := readFile(strings.TrimSuffix(in, "_input") + "_label")
			if label == "" {
				label = device
			}
			temps = append(temps, Temp{Device: device, Label: label, Kind: kind, C: v / 1000})
		}

		inputs, _ = filepath.Glob(filepath.Join(dir, "fan*_input"))
		sort.Slice(inputs, func(i, j int) bool { return sensorIndex(inputs[i]) < sensorIndex(inputs[j]) })
		for _, in := range inputs {
			rpm, err := strconv.Atoi(readFile(in))
			if err != nil {
				continue
			}
			n := sensorIndex(in)
			label := readFile(strings.TrimSuffix(in, "_input") + "_label")
			if label == "" {
				label = i18n.Tf("Ventilador %d", n)
			}
			duty := -1.0
			if pwm, err := strconv.Atoi(readFile(filepath.Join(dir, "pwm"+strconv.Itoa(n)))); err == nil {
				duty = float64(pwm) * 100 / 255
			}
			fans = append(fans, Fan{Device: device, Label: label, RPM: rpm, Duty: duty})
		}
	}
	return temps, fans
}

// sensorIndex saca el número de "temp3_input" o "fan2_input".
func sensorIndex(path string) int {
	base := filepath.Base(path)
	base = strings.TrimSuffix(base, "_input")
	n, _ := strconv.Atoi(strings.TrimLeft(base, "abcdefghijklmnopqrstuvwxyz"))
	return n
}
