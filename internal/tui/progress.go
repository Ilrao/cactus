package tui

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"

	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/progress"
)

// Progress es la pantalla mientras se instala: el cactus se va coloreando
// de abajo hacia arriba con el porcentaje, como en Omarchy. Lo que imprimen
// los comandos no se ve salvo que se pida con la tecla d; queda entero en
// el registro.
type Progress struct {
	t        theme
	title    string
	logPath  string
	tracker  *progress.Tracker
	lines    <-chan string
	done     <-chan error
	log      []string
	showLog  bool
	finished bool
	err      error
	width    int
	height   int
	started  chan<- struct{}
}

type lineMsg string
type doneMsg struct{ err error }
type quitMsg struct{}

// NewProgress arma la pantalla. lines trae la salida de los comandos (una
// línea por mensaje) y done se cierra o recibe el error al terminar.
func NewProgress(style, title, logPath string, tr *progress.Tracker, lines <-chan string, done <-chan error) Progress {
	return Progress{t: themeFor(style), title: title, logPath: logPath, tracker: tr, lines: lines, done: done, width: 80, height: 24}
}

// OnStart avisa por started cuando la pantalla ya está dibujada (para no
// soltar la terminal antes de que exista).
func (m Progress) OnStart(started chan<- struct{}) Progress {
	m.started = started
	return m
}

// Err es el error de la instalación, si hubo.
func (m Progress) Err() error { return m.err }

func (m Progress) waitLine() tea.Cmd {
	return func() tea.Msg {
		l, ok := <-m.lines
		if !ok {
			return nil
		}
		return lineMsg(l)
	}
}

func (m Progress) waitDone() tea.Cmd {
	return func() tea.Msg { return doneMsg{<-m.done} }
}

func (m Progress) Init() tea.Cmd {
	cmds := []tea.Cmd{m.waitLine(), m.waitDone()}
	if m.started != nil {
		started := m.started
		cmds = append(cmds, func() tea.Msg { close(started); return nil })
	}
	return tea.Batch(cmds...)
}

func (m Progress) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case lineMsg:
		if m.tracker.Feed(string(msg)) {
			line := clean(string(msg))
			if strings.TrimSpace(line) == "" {
				return m, m.waitLine()
			}
			m.log = append(m.log, line)
			if len(m.log) > 400 {
				m.log = m.log[len(m.log)-400:]
			}
		}
		return m, m.waitLine()
	case doneMsg:
		m.finished, m.err = true, msg.err
		if msg.err == nil {
			m.tracker.Feed(progress.Marker + " done")
			return m, tea.Tick(1500*time.Millisecond, func(time.Time) tea.Msg { return quitMsg{} })
		}
	case quitMsg:
		return m, tea.Quit
	case tea.KeyMsg:
		switch msg.String() {
		case "d":
			m.showLog = !m.showLog
		case "enter", "q", "esc":
			if m.finished {
				return m, tea.Quit
			}
		case "ctrl+c":
			// A mitad de la instalación no se corta: quedaría el sistema
			// a medio instalar. Al terminar (o si falló), sí.
			if m.finished {
				return m, tea.Quit
			}
		}
	}
	return m, nil
}

// fillColors decide el color de cada píxel del cactus para un porcentaje:
// las filas de abajo con su color y las de arriba apagadas. El suelo tiene
// color siempre: lo que se llena es el cactus. nil es un píxel vacío.
func fillColors(t theme, percent float64) [][]*lipgloss.Color {
	plant := 0 // filas con cactus (las de arriba del suelo)
	for _, row := range logoPixels {
		if !strings.ContainsRune(row, 'S') {
			plant++
		}
	}
	filled := int(float64(plant)*percent/100 + 0.5)
	grid := make([][]*lipgloss.Color, len(logoPixels))
	for y, row := range logoPixels {
		for _, px := range row {
			c, ok := t.logoColors[px]
			if !ok {
				grid[y] = append(grid[y], nil)
				continue
			}
			if px != 'S' && y < plant-filled {
				c = t.logoEmpty
			}
			grid[y] = append(grid[y], &c)
		}
	}
	return grid
}

// renderFill dibuja el cactus grande: cada píxel, dos columnas por una fila.
func renderFill(t theme, percent float64) string {
	var lines []string
	for _, row := range fillColors(t, percent) {
		var b strings.Builder
		for _, c := range row {
			if c == nil {
				b.WriteString("  ")
				continue
			}
			b.WriteString(lipgloss.NewStyle().Foreground(*c).Render("██"))
		}
		lines = append(lines, b.String())
	}
	return strings.Join(lines, "\n")
}

// renderFillSmall es el mismo cactus a la mitad de alto (medios bloques),
// para terminales chicas.
func renderFillSmall(t theme, percent float64) string {
	grid := fillColors(t, percent)
	var lines []string
	for y := 0; y+1 < len(grid); y += 2 {
		var b strings.Builder
		for x := range grid[y] {
			top, bottom := grid[y][x], grid[y+1][x]
			switch {
			case top != nil && bottom != nil && *top == *bottom:
				b.WriteString(lipgloss.NewStyle().Foreground(*top).Render("█"))
			case top != nil && bottom != nil:
				b.WriteString(lipgloss.NewStyle().Foreground(*top).Background(*bottom).Render("▀"))
			case top != nil:
				b.WriteString(lipgloss.NewStyle().Foreground(*top).Render("▀"))
			case bottom != nil:
				b.WriteString(lipgloss.NewStyle().Foreground(*bottom).Render("▄"))
			default:
				b.WriteString(" ")
			}
		}
		lines = append(lines, b.String())
	}
	return strings.Join(lines, "\n")
}

var ansiSeq = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(\x07|\x1b\\)|\x1b[@-Z\\-_]`)

// clean saca de una línea los códigos de color y de control (archinstall y
// pacman los mandan aunque la salida no sea una terminal).
func clean(s string) string {
	s = ansiSeq.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "\t", "    ")
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, s)
}

func (m Progress) View() string {
	t := m.t
	pct := m.tracker.Percent()
	accent := lipgloss.NewStyle().Foreground(t.accent).Bold(true)
	dim := lipgloss.NewStyle().Foreground(t.dim)
	text := lipgloss.NewStyle().Foreground(t.text)
	w := max(m.width-4, 20)

	label := m.tracker.Label()
	switch {
	case m.err != nil:
		label = i18n.T("Algo salió mal")
	case m.finished:
		label = i18n.T("¡Listo!")
	case label == "":
		label = i18n.T("Empezando…")
	}
	label = runewidth.Truncate(label, w, "…")

	var head []string
	if m.title != "" {
		head = append(head, accent.Render(m.title), "")
	}
	status := []string{"", accent.Render(fmt.Sprintf("%d %%", int(pct))), text.Render(label)}

	var tail []string
	boxWanted := 0 // líneas de detalle que se quieren mostrar
	if m.err != nil {
		errText := lipgloss.NewStyle().Foreground(t.accent2).Width(w).Align(lipgloss.Center).Render(m.err.Error())
		tail = append(tail, "", errText, "")
		boxWanted = 20
	} else if m.showLog {
		tail = append(tail, "")
		boxWanted = 15
	}
	footer := i18n.T("d: ver el detalle")
	switch {
	case m.err != nil:
		footer = i18n.Tf("El registro completo está en %s · Enter para salir", m.logPath)
	case m.showLog:
		footer = i18n.T("d: ocultar el detalle")
	}
	foot := []string{"", dim.Render(runewidth.Truncate(footer, w, "…"))}

	// Todo tiene que entrar en la pantalla: si no hay lugar, el cactus se
	// achica (o no se muestra) y el detalle usa lo que sobra.
	fixed := len(head) + len(status) + lipgloss.Height(strings.Join(tail, "\n")) + len(foot)
	if len(tail) == 0 {
		fixed = len(head) + len(status) + len(foot)
	}
	minBox := 0
	if boxWanted > 0 {
		minBox = 3 + 2 // tres líneas y el borde
	}
	big, small := len(logoPixels), len(logoPixels)/2
	var logo string
	switch {
	case m.err == nil && m.height >= fixed+big+minBox:
		logo = renderFill(t, pct)
	case m.height >= fixed+small+minBox:
		logo = renderFillSmall(t, pct)
	}
	parts := append([]string{}, head...)
	if logo != "" {
		parts = append(parts, logo)
	}
	parts = append(parts, status...)
	parts = append(parts, tail...)
	if boxWanted > 0 {
		room := m.height - fixed - lipgloss.Height(logo) - 2
		parts = append(parts, m.logBox(min(boxWanted, room)))
	}
	parts = append(parts, foot...)
	page := lipgloss.JoinVertical(lipgloss.Center, parts...)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, page)
}

// logBox muestra las últimas líneas de la salida.
func (m Progress) logBox(n int) string {
	n = max(n, 3)
	w := max(min(m.width-6, 100), 20) // ancho del recuadro sin el borde
	inner := w - 2                    // sin el margen de cada lado
	lines := m.log
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = runewidth.Truncate(l, inner, "…")
	}
	if len(out) == 0 {
		out = []string{i18n.T("(todavía nada)")}
	}
	return lipgloss.NewStyle().
		Border(m.t.border).BorderForeground(m.t.dim).
		Foreground(m.t.dim).Width(w).Padding(0, 1).
		Render(strings.Join(out, "\n"))
}
