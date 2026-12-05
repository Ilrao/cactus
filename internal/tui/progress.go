package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Ilrao/cactus/internal/progress"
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
		if m.tracker.Feed(string(msg)) && strings.TrimSpace(string(msg)) != "" {
			m.log = append(m.log, string(msg))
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

// renderFill dibuja el cactus grande (cada píxel, dos columnas por una
// fila) con las filas de abajo coloreadas según el porcentaje. El suelo
// tiene color siempre: lo que se llena es el cactus.
func renderFill(t theme, percent float64) string {
	plant := 0 // filas con cactus (las de arriba del suelo)
	for _, row := range logoPixels {
		if !strings.ContainsRune(row, 'S') {
			plant++
		}
	}
	filled := int(float64(plant)*percent/100 + 0.5)
	var lines []string
	for y, row := range logoPixels {
		var b strings.Builder
		for _, px := range row {
			c, ok := t.logoColors[px]
			if !ok {
				b.WriteString("  ")
				continue
			}
			if px != 'S' && y < plant-filled {
				c = t.logoEmpty
			}
			b.WriteString(lipgloss.NewStyle().Foreground(c).Render("██"))
		}
		lines = append(lines, b.String())
	}
	return strings.Join(lines, "\n")
}

func (m Progress) View() string {
	t := m.t
	pct := m.tracker.Percent()
	accent := lipgloss.NewStyle().Foreground(t.accent).Bold(true)
	dim := lipgloss.NewStyle().Foreground(t.dim)
	text := lipgloss.NewStyle().Foreground(t.text)

	label := m.tracker.Label()
	switch {
	case m.err != nil:
		label = "Algo salió mal"
	case m.finished:
		label = "¡Listo!"
	case label == "":
		label = "Empezando…"
	}
	if w := m.width - 4; w > 10 && len([]rune(label)) > w {
		label = string([]rune(label)[:w-1]) + "…"
	}

	parts := []string{
		renderFill(t, pct),
		"",
		accent.Render(fmt.Sprintf("%d %%", int(pct))),
		text.Render(label),
	}
	if m.title != "" {
		parts = append([]string{accent.Render(m.title), ""}, parts...)
	}

	if m.err != nil {
		errStyle := lipgloss.NewStyle().Foreground(t.accent2)
		parts = append(parts, "", errStyle.Render(m.err.Error()))
		parts = append(parts, "", m.logBox(12))
		parts = append(parts, "", dim.Render("El registro completo está en "+m.logPath+" · Enter para salir"))
	} else {
		if m.showLog {
			parts = append(parts, "", m.logBox(m.height-30))
		}
		hint := "d: ver el detalle"
		if m.showLog {
			hint = "d: ocultar el detalle"
		}
		parts = append(parts, "", dim.Render(hint))
	}
	page := lipgloss.JoinVertical(lipgloss.Center, parts...)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, page)
}

// logBox muestra las últimas líneas de la salida.
func (m Progress) logBox(n int) string {
	n = max(n, 5)
	w := max(min(m.width-6, 100), 20)
	lines := m.log
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	out := make([]string, len(lines))
	for i, l := range lines {
		if len([]rune(l)) > w {
			l = string([]rune(l)[:w-1]) + "…"
		}
		out[i] = l
	}
	if len(out) == 0 {
		out = []string{"(todavía nada)"}
	}
	return lipgloss.NewStyle().
		Border(m.t.border).BorderForeground(m.t.dim).
		Foreground(m.t.dim).Width(w).Padding(0, 1).
		Render(strings.Join(out, "\n"))
}
