// Package progress calcula cuánto falta de una instalación leyendo lo que
// imprimen pacman, paru, makepkg y archinstall, más los avisos de cactus
// (líneas que empiezan con Marker).
package progress

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/oarpy/cactus/internal/i18n"
)

// Marker empieza las líneas que cactus escribe para el seguidor. No se
// muestran en el detalle.
const Marker = "::cactus::"

// Phase es una parte de la instalación con su peso en el total.
type Phase struct {
	ID     string
	Label  string
	Weight float64
}

// Tracker sigue el avance. Percent va de 0 a 100 y nunca baja.
type Tracker struct {
	phases  []Phase
	current int     // índice de la fase actual (-1: ninguna)
	inPhase float64 // avance dentro de la fase actual, de 0 a 1
	label   string
	done    bool

	// pacman: total de la transacción, descargados e instalados.
	total, downloaded, installed int
	// Para las fases con varias transacciones (archinstall, AUR).
	segLo, segHi float64
	// Pasos contados (AUR, paquetes locales, configuración).
	steps, stepsDone int
	straps           int
}

// New arma un seguidor con las fases en orden.
func New(phases ...Phase) *Tracker {
	return &Tracker{phases: phases, current: -1}
}

// Existing son las fases de la instalación sobre un sistema existente, en
// el orden en que pasan: primero se compila lo de AUR (sin root), después
// se instala todo junto como root y al final se configura el usuario. Las
// que no hacen falta se dejan afuera para que el porcentaje sea parejo.
func Existing(repo, aur, local, setupSteps int) *Tracker {
	var ph []Phase
	if aur+local > 0 {
		ph = append(ph, Phase{"aur", i18n.M("Compilando paquetes de AUR"), 0.25})
	}
	if repo > 0 {
		ph = append(ph, Phase{"repo", i18n.M("Instalando paquetes"), 0.55})
	}
	ph = append(ph, Phase{"root", i18n.M("Configurando el sistema"), 0.05})
	ph = append(ph, Phase{"setup", i18n.M("Configurando tu usuario"), 0.15})
	t := New(ph...)
	t.steps = setupSteps
	return t
}

// Fresh es la instalación limpia con archinstall.
func Fresh() *Tracker {
	return New(
		Phase{"archinstall", i18n.M("Preparando el disco"), 0.6},
		// cactus finish, dentro del sistema nuevo.
		Phase{"aur", i18n.M("Compilando paquetes de AUR"), 0.15},
		Phase{"repo", i18n.M("Instalando paquetes"), 0.08},
		Phase{"root", i18n.M("Configurando el sistema"), 0.02},
		Phase{"setup", i18n.M("Configurando tu usuario"), 0.15},
	)
}

var (
	reTotal     = regexp.MustCompile(`^Packages \((\d+)\)`)
	reInstall   = regexp.MustCompile(`^\(\s*(\d+)/(\d+)\) (installing|upgrading|reinstalling|downgrading) (\S+)`)
	reDownload  = regexp.MustCompile(`^\s*(\S+) downloading\.\.\.`)
	reMaking    = regexp.MustCompile(`^==> Making package: (\S+)`)
	reStrapping = regexp.MustCompile(`^Installing packages: \[(.*)\]`)
)

// Hitos de archinstall: porcentaje del total y lo que se muestra.
var archinstallSteps = []struct {
	prefix  string
	percent float64
	label   string
}{
	{"Wiping partitions", 2, i18n.M("Borrando el disco")},
	{"Creating partitions", 4, i18n.M("Creando las particiones")},
	{"Creating subvolumes", 5, i18n.M("Creando los subvolúmenes")},
	{"Starting installation", 6, i18n.M("Empezando la instalación")},
	{"Adding bootloader", 88, i18n.M("Instalando el arranque")},
	{"Setting up swap on zram", 90, i18n.M("Configurando la memoria")},
	{"Creating user", 92, i18n.M("Creando tu usuario")},
	{"Executing custom command", 95, i18n.M("Dejando lista la configuración de cactus")},
	{"Installation completed", 100, i18n.M("Instalación terminada")},
}

// Feed procesa una línea de salida. Devuelve false si es un aviso de
// cactus que no hay que mostrar en el detalle.
func (t *Tracker) Feed(line string) bool {
	line = strings.TrimRight(line, "\r")
	if strings.HasPrefix(line, Marker) {
		t.marker(strings.Fields(strings.TrimPrefix(line, Marker)))
		return false
	}
	if t.current < 0 {
		return true
	}
	phase := t.phases[t.current].ID

	if phase == "archinstall" {
		t.archinstall(line)
		return true
	}

	switch {
	case reTotal.MatchString(line):
		n, _ := strconv.Atoi(reTotal.FindStringSubmatch(line)[1])
		t.total, t.downloaded, t.installed = n, 0, 0
	case reDownload.MatchString(line):
		t.downloaded++
		t.label = i18n.Tf("Bajando %s", pkgName(reDownload.FindStringSubmatch(line)[1]))
	case reInstall.MatchString(line):
		m := reInstall.FindStringSubmatch(line)
		i, _ := strconv.Atoi(m[1])
		n, _ := strconv.Atoi(m[2])
		if t.total == 0 || n > t.total {
			t.total = n
		}
		t.installed = i
		t.label = i18n.Tf("Instalando %s", m[4])
	case reMaking.MatchString(line):
		t.label = i18n.Tf("Compilando %s", reMaking.FindStringSubmatch(line)[1])
	}
	t.update()
	return true
}

// pacmanFraction es el avance de una transacción de pacman: bajar pesa
// menos que instalar.
func (t *Tracker) pacmanFraction() float64 {
	if t.total == 0 {
		return 0
	}
	d := min(float64(t.downloaded)/float64(t.total), 1)
	i := min(float64(t.installed)/float64(t.total), 1)
	return 0.35*d + 0.65*i
}

func (t *Tracker) update() {
	var f float64
	switch t.phases[t.current].ID {
	case "repo":
		f = t.pacmanFraction()
	case "aur":
		if t.steps > 0 {
			f = float64(t.stepsDone) / float64(t.steps)
		}
	case "setup":
		if t.steps > 0 {
			f = float64(t.stepsDone) / float64(t.steps)
		}
	default:
		return
	}
	t.inPhase = max(t.inPhase, min(f, 1))
}

func (t *Tracker) archinstall(line string) {
	line = strings.TrimSpace(line)
	for _, s := range archinstallSteps {
		if strings.HasPrefix(line, s.prefix) {
			t.setTotal(s.percent)
			t.label = i18n.T(s.label)
			// Termina todo solo si archinstall era lo último (sin cactus
			// finish después).
			if s.percent >= 100 && t.current == len(t.phases)-1 {
				t.done = true
			}
			return
		}
	}
	// Cada pacstrap ocupa un tramo: la base va de 6 a 30 y los demás se
	// reparten hasta 86, más grande cuantos más paquetes tengan.
	// reparten hasta 86, más grande cuantos más paquetes tenga (el total
	// real, con dependencias, llega en la línea "Packages (N)").
	if reStrapping.MatchString(line) {
		t.straps++
		t.total, t.downloaded, t.installed = 0, 0, 0
		lo := t.Percent()
		if t.straps == 1 {
			t.segLo, t.segHi = max(lo, 6), 30
			t.label = i18n.T("Instalando Arch Linux")
		} else {
			t.segLo, t.segHi = max(lo, 30), max(lo, 30)
			t.label = i18n.T("Instalando paquetes")
		}
		return
	}
	switch {
	case reTotal.MatchString(line):
		n, _ := strconv.Atoi(reTotal.FindStringSubmatch(line)[1])
		t.total = n
		if t.straps > 1 {
			t.segHi = t.segLo + (86-t.segLo)*float64(n)/float64(n+40)
		}
	case reDownload.MatchString(line):
		t.downloaded++
	case reInstall.MatchString(line):
		m := reInstall.FindStringSubmatch(line)
		t.installed, _ = strconv.Atoi(m[1])
		if n, _ := strconv.Atoi(m[2]); n > t.total {
			t.total = n
		}
		t.label = i18n.Tf("Instalando %s", m[4])
	default:
		return
	}
	if t.segHi > t.segLo {
		t.setTotal(t.segLo + (t.segHi-t.segLo)*t.pacmanFraction())
	}
}

// setTotal pone el porcentaje total (solo en fases de peso 1, como archinstall).
func (t *Tracker) setTotal(p float64) {
	t.inPhase = max(t.inPhase, min(p/100, 1))
}

// marker procesa los avisos de cactus:
//
//	phase <id>         empieza una fase
//	steps <n>          la fase tiene n pasos contados
//	step <texto…>      empieza un paso (lo muestra)
//	step-done          terminó un paso
//	done               terminó todo
func (t *Tracker) marker(f []string) {
	if len(f) == 0 {
		return
	}
	switch f[0] {
	case "phase":
		if len(f) < 2 {
			return
		}
		for i, p := range t.phases {
			if p.ID == f[1] && i >= t.current {
				t.current, t.inPhase = i, 0
				t.label = i18n.T(p.Label)
				t.total, t.downloaded, t.installed, t.stepsDone = 0, 0, 0, 0
				if p.ID != "setup" {
					t.steps = 0
				}
			}
		}
	case "steps":
		if len(f) > 1 {
			t.steps, _ = strconv.Atoi(f[1])
			t.stepsDone = 0
		}
	case "step":
		t.label = i18n.T(strings.Join(f[1:], " "))
	case "step-done":
		t.stepsDone++
		if t.current >= 0 {
			t.update()
		}
	case "done":
		t.done = true
		t.current = len(t.phases) - 1
		t.inPhase = 1
	}
}

// Percent es el avance total, de 0 a 100.
func (t *Tracker) Percent() float64 {
	if t.done {
		return 100
	}
	if t.current < 0 {
		return 0
	}
	var total, sum float64
	for _, p := range t.phases {
		total += p.Weight
	}
	for i := 0; i < t.current; i++ {
		sum += t.phases[i].Weight
	}
	sum += t.phases[t.current].Weight * t.inPhase
	return min(100, 100*sum/total)
}

// Label es lo que se está haciendo ahora.
func (t *Tracker) Label() string { return t.label }

// Done dice si terminó.
func (t *Tracker) Done() bool { return t.done }

// pkgName saca la versión de "firefox-133.0-1-x86_64".
func pkgName(file string) string {
	parts := strings.Split(file, "-")
	if len(parts) > 3 {
		return strings.Join(parts[:len(parts)-3], "-")
	}
	return file
}
