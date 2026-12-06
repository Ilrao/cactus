package pkgsearch

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os/exec"
	"regexp"
	"strings"

	"github.com/Oarrrr/cactus/internal/plan"
	"github.com/Oarrrr/cactus/internal/progress"
)

// Event es una línea de `cactus pkg install --json`: lo que lee el launcher
// para mostrar la instalación sin abrir una terminal.
//
//	start     empezó (Name, Source: "repo" o "aur")
//	progress  avance de 0 a 100 y qué se está haciendo (Percent, Label)
//	log       una línea de pacman, paru o yay (Text)
//	done      terminó bien
//	error     falló o se canceló (Message; Cancelled si se canceló la autorización)
//
// La contraseña la pide polkit (el agente de cactushell); el launcher la
// muestra en su ventana mientras esta instalación espera.
type Event struct {
	Event     string  `json:"event"`
	Name      string  `json:"name,omitempty"`
	Source    string  `json:"source,omitempty"`
	Percent   float64 `json:"percent,omitempty"`
	Label     string  `json:"label,omitempty"`
	Text      string  `json:"text,omitempty"`
	Message   string  `json:"message,omitempty"`
	Cancelled bool    `json:"cancelled,omitempty"`
}

// installCommand arma el comando que instala name sin preguntar nada (no
// hay terminal donde contestar). Los de los repos van con pkexec pacman;
// los de AUR con paru o yay usando pkexec en vez de sudo.
var installCommand = func(ctx context.Context, name string) (*exec.Cmd, string, error) {
	if exec.CommandContext(ctx, "pacman", "-Si", "--", name).Run() == nil {
		pk, err := exec.LookPath("pkexec")
		if err != nil {
			return nil, "", errors.New("pkexec no está instalado: hace falta el paquete polkit")
		}
		pacman, err := exec.LookPath("pacman")
		if err != nil {
			return nil, "", err
		}
		return exec.CommandContext(ctx, pk, pacman, "-S", "--needed", "--noconfirm", "--color", "never", "--", name), "repo", nil
	}
	switch plan.AURHelper() {
	case "paru":
		return exec.CommandContext(ctx, "paru", "-S", "--needed", "--noconfirm", "--skipreview", "--color", "never",
			"--sudo", "pkexec", "--", name), "aur", nil
	case "yay":
		return exec.CommandContext(ctx, "yay", "-S", "--needed", "--noconfirm", "--color", "never",
			"--answerdiff", "None", "--answerclean", "None", "--answeredit", "None",
			"--sudo", "pkexec", "--", name), "aur", nil
	}
	return nil, "", fmt.Errorf("%s es de AUR y no hay paru ni yay instalados", name)
}

var ansiSeq = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(\x07|\x1b\\)|\x1b[@-Z\\-_]`)

// InstallEvents instala name y va escribiendo en out un Event por línea.
// Devuelve error si la instalación no terminó bien (también lo informa
// como evento).
func InstallEvents(ctx context.Context, name string, allowX11 bool, out io.Writer) error {
	enc := json.NewEncoder(out)
	emit := func(e Event) { enc.Encode(e) }
	fail := func(err error, cancelled bool) error {
		emit(Event{Event: "error", Message: err.Error(), Cancelled: cancelled})
		return err
	}
	if IsX11(name) && !allowX11 {
		return fail(fmt.Errorf("%s es de X11 y cactus es solo Wayland: no se instala", name), false)
	}
	cmd, source, err := installCommand(ctx, name)
	if err != nil {
		return fail(err, false)
	}
	emit(Event{Event: "start", Name: name, Source: source})
	// La primera línea del registro es el comando, como en una terminal.
	emit(Event{Event: "log", Text: "$ " + shownCommand(source, name)})

	pr, pw := io.Pipe()
	cmd.Stdout, cmd.Stderr = pw, pw
	cmd.Env = append(cmd.Environ(), "LC_ALL=C") // las líneas que se leen son las de pacman en inglés
	if err := cmd.Start(); err != nil {
		return fail(err, false)
	}
	waited := make(chan error, 1)
	go func() {
		err := cmd.Wait()
		pw.Close()
		waited <- err
	}()

	follow := newFollower(source)
	last := -1.0
	sc := bufio.NewScanner(pr)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	sc.Split(splitLines)
	for sc.Scan() {
		line := strings.TrimSpace(ansiSeq.ReplaceAllString(sc.Text(), ""))
		if line == "" {
			continue
		}
		if !progressBar.MatchString(line) {
			emit(Event{Event: "log", Text: Spanish(line)})
		}
		if p, label := follow.feed(line); p != last {
			last = p
			emit(Event{Event: "progress", Percent: p, Label: label})
		}
	}
	if err := <-waited; err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			switch exit.ExitCode() {
			case 126:
				return fail(errors.New("se canceló la autorización"), true)
			case 127:
				return fail(errors.New("no se pudo autorizar: la contraseña no fue aceptada"), false)
			}
		}
		return fail(fmt.Errorf("no se pudo instalar %s (%v)", name, err), false)
	}
	emit(Event{Event: "progress", Percent: 100, Label: "Listo"})
	emit(Event{Event: "log", Text: name + " se instaló correctamente"})
	emit(Event{Event: "done", Name: name})
	return nil
}

// shownCommand es el comando como lo escribiría una persona (sin la ruta
// de pacman ni las opciones de color).
func shownCommand(source, name string) string {
	if source == "aur" {
		return plan.AURHelper() + " -S --needed --noconfirm " + name
	}
	return "pkexec pacman -S --needed --noconfirm " + name
}

// progressBar reconoce las barras de descarga de pacman ("… [####--] 45%"):
// cuentan para el avance, pero en el registro serían cientos de líneas.
var progressBar = regexp.MustCompile(`\[[#\-o c]*\]\s+\d+%$|\d+(\.\d+)?\s*[KMG]iB/s`)

// spanish traduce las líneas más comunes de pacman (que corre en inglés
// para poder leer su salida) para mostrarlas en el launcher.
var spanish = []struct {
	re   *regexp.Regexp
	with string
}{
	{regexp.MustCompile(`^resolving dependencies\.\.\.$`), "resolviendo dependencias..."},
	{regexp.MustCompile(`^looking for conflicting packages\.\.\.$`), "buscando conflictos entre paquetes..."},
	{regexp.MustCompile(`^Packages \((\d+)\)`), "Paquetes ($1)"},
	{regexp.MustCompile(`^Total Download Size:`), "Tamaño de la descarga:"},
	{regexp.MustCompile(`^Total Installed Size:`), "Tamaño instalado:"},
	{regexp.MustCompile(`^Net Upgrade Size:`), "Cambio de tamaño:"},
	{regexp.MustCompile(`^:: Proceed with installation\?.*$`), ":: Procediendo con la instalación..."},
	{regexp.MustCompile(`^:: Retrieving packages\.\.\.$`), ":: Descargando paquetes..."},
	{regexp.MustCompile(`^(\S+) downloading\.\.\.$`), "descargando $1..."},
	{regexp.MustCompile(`^checking keyring\.\.\.$`), "revisando el llavero..."},
	{regexp.MustCompile(`^checking package integrity\.\.\.$`), "verificando la integridad de los paquetes..."},
	{regexp.MustCompile(`^loading package files\.\.\.$`), "cargando los paquetes..."},
	{regexp.MustCompile(`^checking for file conflicts\.\.\.$`), "buscando conflictos de archivos..."},
	{regexp.MustCompile(`^checking available disk space\.\.\.$`), "revisando el espacio en disco..."},
	{regexp.MustCompile(`^:: Processing package changes\.\.\.$`), ":: Procesando los cambios..."},
	{regexp.MustCompile(`^\((\d+/\d+)\) installing (\S+)`), "($1) instalando $2"},
	{regexp.MustCompile(`^\((\d+/\d+)\) upgrading (\S+)`), "($1) actualizando $2"},
	{regexp.MustCompile(`^installing (\S+)\.\.\.$`), "instalando $1..."},
	{regexp.MustCompile(`^:: Running post-transaction hooks\.\.\.$`), ":: Ejecutando hooks posteriores a la transacción..."},
	{regexp.MustCompile(`^warning: (\S+) is up to date -- skipping$`), "aviso: $1 ya está al día"},
	{regexp.MustCompile(`^there is nothing to do$`), "no hay nada para hacer"},
	{regexp.MustCompile(`^==> Making package: (\S+)`), "==> Compilando $1"},
	{regexp.MustCompile(`^==> Finished making: (\S+)`), "==> Terminó de compilar $1"},
}

// Spanish devuelve la línea traducida si es una de las conocidas.
func Spanish(line string) string {
	for _, t := range spanish {
		if t.re.MatchString(line) {
			return t.re.ReplaceAllString(line, t.with)
		}
	}
	return line
}

// splitLines corta en \n y también en \r: pacman redibuja las barras de
// progreso con \r.
func splitLines(data []byte, atEOF bool) (int, []byte, error) {
	if i := bytes.IndexAny(data, "\r\n"); i >= 0 {
		return i + 1, data[:i], nil
	}
	if atEOF && len(data) > 0 {
		return len(data), data, nil
	}
	return 0, nil, nil
}

// follower calcula el avance. De los repos es una transacción de pacman.
// De AUR, compilar pesa el 60 % (cada línea "==> " de makepkg suma un poco)
// y la transacción de pacman del final, el resto.
type follower struct {
	aur      bool
	building bool
	steps    int
	pacman   *progress.Tracker
	label    string
}

func newFollower(source string) *follower {
	f := &follower{aur: source == "aur", building: source == "aur", label: "Preparando"}
	f.pacman = progress.New(progress.Phase{ID: "repo", Label: "Instalando", Weight: 1})
	f.pacman.Feed(progress.Marker + " phase repo")
	return f
}

func (f *follower) feed(line string) (float64, string) {
	if f.building {
		switch {
		case strings.HasPrefix(line, "==> Making package:"):
			if name := strings.Fields(strings.TrimPrefix(line, "==> Making package:")); len(name) > 0 {
				f.label = "Compilando " + name[0]
			}
			f.steps++
		case strings.HasPrefix(line, "==> "):
			f.steps++
		case strings.HasPrefix(line, "Packages ("):
			f.building = false
		}
		if f.building {
			return round(60 * math.Min(0.95, float64(f.steps)/16)), f.label
		}
	}
	f.pacman.Feed(line)
	if l := f.pacman.Label(); l != "" && l != "Instalando" {
		f.label = l
	}
	p := f.pacman.Percent()
	if f.aur {
		p = 60 + 0.4*p
	}
	return round(p), f.label
}

func round(p float64) float64 { return math.Round(p) }
