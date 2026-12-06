// Package tui es el instalador interactivo de cactus.
//
// Tiene la estructura de archinstall (un menú con todas las opciones y su
// valor actual, más "Instalar" al final) y el aspecto de cactushell.
package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/oarpy/cactus/internal/archinstall"
	"github.com/oarpy/cactus/internal/catalog"
	"github.com/oarpy/cactus/internal/distro"
	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/plan"
)

type screen int

const (
	screenMenu screen = iota
	screenPicker
	screenText
	screenConfirm
)

type itemKind int

const (
	itemHeader itemKind = iota
	itemCategory
	itemText
	itemInstall
)

// item es una fila del menú.
type item struct {
	kind  itemKind
	cat   int    // índice en Model.cats, para itemCategory
	field string // para itemText
	title string
}

// ConfirmWord es lo que hay que escribir para confirmar que se borra el disco.
const ConfirmWord = "erase"

// Result es lo que devuelve la TUI al cerrarse.
type Result struct {
	Selection plan.Selection
	Password  string
	Confirmed bool
}

// Model es el estado de la TUI.
type Model struct {
	distro    distro.Info
	opts      Options
	cats      []catalog.Category
	items     []item
	sel       plan.Selection
	password  string
	touched   map[string]bool
	buildPlan func(plan.Selection) plan.Plan

	screen  screen
	cursor  int             // índice en items
	pcursor int             // fila dentro del selector (sobre la lista filtrada)
	pending map[string]bool // copia de trabajo del selector
	filter  string

	input    textinput.Model
	pwFirst  string // primera vez que se escribió la contraseña
	inputErr string

	confirmed bool
	width     int
	height    int
}

// New crea la TUI. buildPlan arma el resumen que se muestra antes de instalar.
func New(d distro.Info, sel plan.Selection, buildPlan func(plan.Selection) plan.Plan, opts Options) Model {
	cats, items := buildItems(opts)
	m := Model{
		distro: d, opts: opts, cats: cats, items: items,
		sel:       withDefaults(sel, cats, opts.Fresh),
		touched:   map[string]bool{},
		buildPlan: buildPlan,
		width:     80, height: 40,
	}
	m.cursor = m.nextSelectable(-1, 1)
	// En la instalación limpia, el teclado y la zona horaria sugeridos
	// siguen al idioma que viene elegido (salvo que ya vengan en sel).
	if opts.Fresh {
		if loc := first(m.sel["language"]); loc != "" {
			_, kb := sel["keyboard"]
			_, tz := sel["timezone"]
			m.touched["keyboard"], m.touched["timezone"] = kb, tz
			m.applyLanguage(loc)
			m.touched = map[string]bool{}
		}
	}
	return m
}

// Result devuelve la selección final.
func (m Model) Result() Result {
	return Result{Selection: m.sel, Password: m.password, Confirmed: m.confirmed}
}

func (m Model) Init() tea.Cmd { return nil }

func (m Model) item() item { return m.items[m.cursor] }

func (m Model) category() catalog.Category { return m.cats[m.item().cat] }

func (m Model) installIndex() int { return len(m.items) - 1 }

// nextSelectable mueve el cursor salteando los encabezados de sección.
func (m Model) nextSelectable(from, dir int) int {
	n := len(m.items)
	i := from
	for range n {
		i = (i + dir + n) % n
		if m.items[i].kind != itemHeader {
			return i
		}
	}
	return from
}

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
		case screenText:
			return m.updateText(msg)
		case screenConfirm:
			return m.updateConfirm(msg)
		}
	}
	return m, nil
}

func (m Model) updateMenu(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		m.cursor = m.nextSelectable(m.cursor, -1)
	case "down", "j", "tab":
		m.cursor = m.nextSelectable(m.cursor, 1)
	case "i":
		m.cursor = m.installIndex()
		m.openConfirm()
	case "enter", " ", "right", "l":
		switch m.item().kind {
		case itemInstall:
			m.openConfirm()
		case itemCategory:
			m.openPicker()
		case itemText:
			m.openText()
		}
	case "q", "esc":
		return m, tea.Quit
	}
	return m, nil
}

// --- Selector de opciones ---

func (m *Model) openPicker() {
	c := m.category()
	m.pending = map[string]bool{}
	for _, id := range m.sel[c.ID] {
		m.pending[id] = true
	}
	m.filter = ""
	m.pcursor = 0
	for i, o := range m.visibleOptions() {
		if m.pending[o.ID] {
			m.pcursor = i
			break
		}
	}
	m.screen = screenPicker
}

// visibleOptions devuelve las opciones que coinciden con el filtro.
func (m Model) visibleOptions() []catalog.Option {
	c := m.category()
	if m.filter == "" {
		return c.Options
	}
	f := strings.ToLower(m.filter)
	var out []catalog.Option
	for _, o := range c.Options {
		if strings.Contains(strings.ToLower(i18n.T(o.Label)+" "+o.ID+" "+i18n.T(o.Desc)), f) {
			out = append(out, o)
		}
	}
	return out
}

func (m Model) updatePicker(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	c := m.category()
	opts := m.visibleOptions()
	n := len(opts)
	key := msg.String()

	// En las listas con búsqueda, las letras escriben en el filtro.
	if c.Filter && msg.Type == tea.KeyRunes {
		m.filter += string(msg.Runes)
		m.pcursor = 0
		return m, nil
	}
	if c.Filter && msg.Type == tea.KeyBackspace {
		if r := []rune(m.filter); len(r) > 0 {
			m.filter = string(r[:len(r)-1])
			m.pcursor = 0
		}
		return m, nil
	}

	switch key {
	case "up", "k":
		if n > 0 {
			m.pcursor = (m.pcursor + n - 1) % n
		}
	case "down", "j", "tab":
		if n > 0 {
			m.pcursor = (m.pcursor + 1) % n
		}
	case " ", "x":
		if n == 0 {
			break
		}
		id := opts[m.pcursor].ID
		if c.Multi {
			m.pending[id] = !m.pending[id]
		} else {
			m.pending = map[string]bool{id: true}
		}
	case "enter":
		if !c.Multi {
			if n == 0 {
				break
			}
			m.pending = map[string]bool{opts[m.pcursor].ID: true}
		}
		var chosen []string
		for _, o := range c.Options { // conserva el orden del catálogo
			if m.pending[o.ID] {
				chosen = append(chosen, o.ID)
			}
		}
		m.sel = cloneSel(m.sel)
		m.sel[c.ID] = chosen
		m.touched[c.ID] = true
		if c.ID == "language" && len(chosen) > 0 {
			m.applyLanguage(chosen[0])
		}
		m.screen = screenMenu
	case "esc", "left", "h", "q":
		if c.Filter && m.filter != "" && key == "esc" {
			m.filter = ""
			m.pcursor = 0
			break
		}
		m.screen = screenMenu
	}
	return m, nil
}

// --- Campos de texto ---

func (m *Model) openText() {
	f := m.item().field
	in := newInput(64)
	if f == fieldPassword {
		in.EchoMode = textinput.EchoPassword
		in.EchoCharacter = '•'
	} else if v := m.sel[f]; len(v) > 0 {
		in.SetValue(v[0])
	}
	m.input = in
	m.pwFirst = ""
	m.inputErr = ""
	m.screen = screenText
}

func (m Model) updateText(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	f := m.item().field
	switch msg.Type {
	case tea.KeyEsc:
		m.screen = screenMenu
		return m, nil
	case tea.KeyEnter:
		v := strings.TrimSpace(m.input.Value())
		var err error
		switch f {
		case fieldHostname:
			err = archinstall.ValidHostname(v)
		case fieldUsername:
			err = archinstall.ValidUsername(v)
		case fieldPassword:
			v = m.input.Value() // la contraseña no se recorta
			if m.pwFirst == "" {
				if err = archinstall.ValidPassword(v); err == nil {
					m.pwFirst = v
					m.input.SetValue("")
					m.inputErr = ""
					return m, nil
				}
			} else if v != m.pwFirst {
				m.pwFirst = ""
				m.input.SetValue("")
				m.inputErr = i18n.T("Las contraseñas no coinciden. Escribila de nuevo.")
				return m, nil
			}
		}
		if err != nil {
			m.inputErr = err.Error()
			return m, nil
		}
		if f == fieldPassword {
			m.password = v
		} else {
			m.sel = cloneSel(m.sel)
			m.sel[f] = []string{v}
		}
		m.screen = screenMenu
		return m, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

// --- Confirmación ---

func (m *Model) openConfirm() {
	m.screen = screenConfirm
	if m.opts.Fresh {
		m.input = newInput(16)
	}
}

func (m Model) updateConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.Type == tea.KeyEsc {
		m.screen = screenMenu
		return m, nil
	}
	if len(m.missing()) > 0 {
		if msg.Type == tea.KeyEnter {
			m.screen = screenMenu
		}
		return m, nil
	}
	if !m.opts.Fresh {
		switch msg.String() {
		case "enter", "y", "s":
			m.confirmed = true
			return m, tea.Quit
		case "n", "q", "left", "h":
			m.screen = screenMenu
		}
		return m, nil
	}
	if msg.Type == tea.KeyEnter {
		if strings.TrimSpace(strings.ToLower(m.input.Value())) == ConfirmWord {
			m.confirmed = true
			return m, tea.Quit
		}
		return m, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

// newInput crea un campo de texto con el cursor fijo (sin parpadeo, que en
// algunas consolas del ISO no se ve).
func newInput(limit int) textinput.Model {
	in := textinput.New()
	in.Prompt = ""
	in.CharLimit = limit
	in.Cursor.SetMode(cursor.CursorStatic)
	in.Focus()
	return in
}

func cloneSel(s plan.Selection) plan.Selection {
	out := make(plan.Selection, len(s))
	for k, v := range s {
		out[k] = append([]string(nil), v...)
	}
	return out
}
