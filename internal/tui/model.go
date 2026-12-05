// Package tui es el instalador interactivo de cactus.
//
// Tiene la estructura de archinstall (un menú con todas las opciones y su
// valor actual, más "Instalar" al final) y el aspecto de cactushell.
package tui

import (
	"github.com/Ilrao/cactus/internal/catalog"
	"github.com/Ilrao/cactus/internal/distro"
	"github.com/Ilrao/cactus/internal/plan"
	tea "github.com/charmbracelet/bubbletea"
)

type screen int

const (
	screenMenu screen = iota
	screenPicker
	screenConfirm
)

// Result es lo que devuelve la TUI al cerrarse.
type Result struct {
	Selection plan.Selection
	Confirmed bool
}

// Model es el estado de la TUI.
type Model struct {
	distro    distro.Info
	sel       plan.Selection
	buildPlan func(plan.Selection) plan.Plan

	screen  screen
	cursor  int             // fila del menú; len(Categories) es "Instalar"
	pcursor int             // fila dentro del selector de opciones
	pending map[string]bool // copia de trabajo del selector

	confirmed bool
	width     int
	height    int
}

// New crea la TUI con la selección inicial. buildPlan arma el resumen que
// se muestra antes de instalar.
func New(d distro.Info, sel plan.Selection, buildPlan func(plan.Selection) plan.Plan) Model {
	return Model{distro: d, sel: sel, buildPlan: buildPlan, width: 80, height: 24}
}

// Result devuelve la selección final.
func (m Model) Result() Result {
	return Result{Selection: m.sel, Confirmed: m.confirmed}
}

func (m Model) Init() tea.Cmd { return nil }

func (m Model) installRow() int { return len(catalog.Categories) }

func (m Model) category() catalog.Category { return catalog.Categories[m.cursor] }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		switch m.screen {
		case screenMenu:
			return m.updateMenu(msg)
		case screenPicker:
			return m.updatePicker(msg)
		case screenConfirm:
			return m.updateConfirm(msg)
		}
	}
	return m, nil
}

func (m Model) updateMenu(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		m.cursor = (m.cursor + m.installRow()) % (m.installRow() + 1)
	case "down", "j", "tab":
		m.cursor = (m.cursor + 1) % (m.installRow() + 1)
	case "i":
		m.cursor = m.installRow()
		m.screen = screenConfirm
	case "enter", " ", "right", "l":
		if m.cursor == m.installRow() {
			m.screen = screenConfirm
			return m, nil
		}
		m.openPicker()
	case "q", "esc":
		return m, tea.Quit
	}
	return m, nil
}

func (m *Model) openPicker() {
	c := m.category()
	m.pending = map[string]bool{}
	for _, id := range m.sel[c.ID] {
		m.pending[id] = true
	}
	m.pcursor = 0
	for i, o := range c.Options {
		if m.pending[o.ID] {
			m.pcursor = i
			break
		}
	}
	m.screen = screenPicker
}

func (m Model) updatePicker(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	c := m.category()
	n := len(c.Options)
	switch msg.String() {
	case "up", "k":
		m.pcursor = (m.pcursor + n - 1) % n
	case "down", "j", "tab":
		m.pcursor = (m.pcursor + 1) % n
	case " ", "x":
		id := c.Options[m.pcursor].ID
		if c.Multi {
			m.pending[id] = !m.pending[id]
		} else {
			m.pending = map[string]bool{id: true}
		}
	case "enter":
		if !c.Multi {
			m.pending = map[string]bool{c.Options[m.pcursor].ID: true}
		}
		var chosen []string
		for _, o := range c.Options { // conserva el orden del catálogo
			if m.pending[o.ID] {
				chosen = append(chosen, o.ID)
			}
		}
		m.sel = cloneSel(m.sel)
		m.sel[c.ID] = chosen
		m.screen = screenMenu
	case "esc", "left", "h", "q":
		m.screen = screenMenu
	}
	return m, nil
}

func (m Model) updateConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter", "y", "s":
		m.confirmed = true
		return m, tea.Quit
	case "esc", "n", "q", "left", "h":
		m.screen = screenMenu
	}
	return m, nil
}

func cloneSel(s plan.Selection) plan.Selection {
	out := make(plan.Selection, len(s))
	for k, v := range s {
		out[k] = append([]string(nil), v...)
	}
	return out
}
