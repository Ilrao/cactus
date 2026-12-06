package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/oarpy/cactus/internal/catalog"
	"github.com/oarpy/cactus/internal/i18n"
)

func (m Model) theme() theme {
	style := ""
	if s := m.sel["style"]; len(s) > 0 {
		style = s[0]
	}
	return themeFor(style)
}

func (m Model) panelWidth() int {
	w := m.width - 4
	if w > 78 {
		w = 78
	}
	if w < 40 {
		w = 40
	}
	return w
}

func (m Model) View() string {
	t := m.theme()
	var body string
	switch m.screen {
	case screenMenu:
		body = m.viewMenu(t)
	case screenPicker:
		body = m.viewPicker(t)
	case screenText:
		body = m.viewText(t)
	case screenConfirm:
		body = m.viewConfirm(t)
	}
	w := m.panelWidth()
	panel := lipgloss.NewStyle().
		Border(t.border).
		BorderForeground(t.accent).
		Padding(1, 2).
		Width(w).
		Render(body)
	footer := m.footer(t)
	header := m.header(t, true)
	// Si no entra en la pantalla, el logo se achica a una línea.
	if lipgloss.Height(header)+lipgloss.Height(panel)+lipgloss.Height(footer)+2 > m.height {
		header = m.header(t, false)
	}
	page := lipgloss.JoinVertical(lipgloss.Left, header, "", panel, "", footer)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, page)
}

// listRows es cuántas filas de lista entran, descontando encabezado compacto,
// bordes, títulos y pie.
func (m Model) listRows(extra int) int {
	n := m.height - 12 - extra
	if n < 5 {
		n = 5
	}
	return n
}

// window devuelve el rango [from, to) de una lista de n filas que deja
// visible la fila cursor.
func window(n, cursor, rows int) (int, int) {
	if n <= rows {
		return 0, n
	}
	from := cursor - rows/2
	if from < 0 {
		from = 0
	}
	if from+rows > n {
		from = n - rows
	}
	return from, from + rows
}

func (m Model) header(t theme, withLogo bool) string {
	logo := renderLogo(t)
	if !withLogo {
		logo = lipgloss.NewStyle().Foreground(t.accent).Render("▲")
	}
	name := m.distro.Name
	if name == "" {
		name = i18n.T("tu sistema")
	}
	text := lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.NewStyle().Foreground(t.text).Bold(true).Render("cactus"),
		lipgloss.NewStyle().Foreground(t.dim).Render(m.subtitle(name)),
	)
	return lipgloss.JoinHorizontal(lipgloss.Center, logo, "   ", text)
}

func (m Model) footer(t theme) string {
	key := lipgloss.NewStyle().Foreground(t.accent).Bold(true)
	dim := lipgloss.NewStyle().Foreground(t.dim)
	var keys [][2]string
	switch m.screen {
	case screenMenu:
		keys = [][2]string{{"↑↓", i18n.T("moverse")}, {"enter", i18n.T("cambiar")}, {"i", i18n.T("instalar")}, {"q", i18n.T("salir")}}
	case screenText:
		keys = [][2]string{{"enter", i18n.T("aceptar")}, {"esc", i18n.T("volver sin cambios")}}
	case screenPicker:
		if m.category().Filter {
			keys = [][2]string{{i18n.T("escribí"), i18n.T("buscar")}, {"↑↓", i18n.T("moverse")}, {"enter", i18n.T("elegir")}, {"esc", i18n.T("volver")}}
		} else if m.category().Multi {
			keys = [][2]string{{"↑↓", i18n.T("moverse")}, {i18n.T("espacio"), i18n.T("marcar")}, {"enter", i18n.T("listo")}, {"esc", i18n.T("volver sin cambios")}}
		} else {
			keys = [][2]string{{"↑↓", i18n.T("moverse")}, {"enter", i18n.T("elegir")}, {"esc", i18n.T("volver sin cambios")}}
		}
	case screenConfirm:
		switch {
		case len(m.missing()) > 0:
			keys = [][2]string{{"enter", i18n.T("completar")}, {"esc", i18n.T("volver")}}
		case m.opts.Fresh:
			keys = [][2]string{{"enter", i18n.T("confirmar")}, {"esc", i18n.T("volver")}}
		default:
			keys = [][2]string{{"enter", i18n.T("instalar")}, {"esc", i18n.T("volver")}}
		}
	}
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = key.Render(k[0]) + " " + dim.Render(k[1])
	}
	return strings.Join(parts, "    ")
}

// row dibuja una fila; si está seleccionada la resalta con el estilo del tema.
func row(t theme, selected bool, width int, left, right string) string {
	inner := width - lipgloss.Width(t.marker)
	gap := inner - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		right = truncate(right, inner-lipgloss.Width(left)-1)
		gap = inner - lipgloss.Width(left) - lipgloss.Width(right)
		if gap < 1 {
			gap = 1
		}
	}
	line := left + strings.Repeat(" ", gap) + right
	if selected {
		return lipgloss.NewStyle().Background(t.selBg).Foreground(t.selFg).Bold(true).Render(t.marker + line)
	}
	return strings.Repeat(" ", lipgloss.Width(t.marker)) + lipgloss.NewStyle().Foreground(t.text).Render(left) +
		strings.Repeat(" ", gap) + lipgloss.NewStyle().Foreground(t.dim).Render(right)
}

func truncate(s string, n int) string {
	if n <= 1 {
		return ""
	}
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

func (m Model) contentWidth() int { return m.panelWidth() - 4 }

func (m Model) valueLabel(c catalog.Category) string {
	var labels []string
	for _, id := range m.sel[c.ID] {
		if o, ok := c.Option(id); ok {
			labels = append(labels, i18n.T(o.Label))
		}
	}
	if len(labels) == 0 {
		return i18n.T("Ninguno")
	}
	return strings.Join(labels, ", ")
}

func (m Model) subtitle(name string) string {
	if m.opts.Fresh {
		return i18n.T("Instalación limpia de Arch Linux con cactus")
	}
	return i18n.Tf("Instalador para %s", name)
}

func (m Model) itemValue(it item) string {
	switch it.kind {
	case itemCategory:
		return m.valueLabel(m.cats[it.cat])
	case itemText:
		if it.field == fieldPassword {
			if m.password == "" {
				return i18n.T("Sin definir")
			}
			return "••••••••"
		}
		if v := m.sel[it.field]; len(v) > 0 {
			return v[0]
		}
		return i18n.T("Sin definir")
	}
	return ""
}

func (m Model) itemTitle(it item) string {
	if it.kind == itemCategory {
		return i18n.T(m.cats[it.cat].Title)
	}
	return i18n.T(it.title)
}

func (m Model) viewMenu(t theme) string {
	w := m.contentWidth()
	title := lipgloss.NewStyle().Foreground(t.accent).Bold(true).Render(i18n.T("Elegí cómo querés tu sistema"))
	sub := lipgloss.NewStyle().Foreground(t.dim).Width(w).Render(i18n.T("Todo viene con una opción elegida: podés instalar directo o cambiar lo que quieras."))
	if m.opts.Fresh {
		sub = lipgloss.NewStyle().Foreground(t.dim).Width(w).Render(i18n.T("Completá el disco y tu usuario; el resto viene elegido y lo podés cambiar."))
	}
	lines := []string{title, sub, ""}

	rows := m.items[:len(m.items)-1] // "Instalar" va siempre abajo
	from, to := window(len(rows), m.cursor, m.listRows(4))
	if from > 0 {
		lines = append(lines, lipgloss.NewStyle().Foreground(t.dim).Render("  "+i18n.T("↑ más arriba")))
	}
	for i := from; i < to; i++ {
		it := rows[i]
		if it.kind == itemHeader {
			if i > from {
				lines = append(lines, "")
			}
			lines = append(lines, lipgloss.NewStyle().Foreground(t.accent2).Bold(true).Render(i18n.T(it.title)))
			continue
		}
		lines = append(lines, row(t, m.cursor == i, w, m.itemTitle(it), m.itemValue(it)))
	}
	if to < len(rows) {
		lines = append(lines, lipgloss.NewStyle().Foreground(t.dim).Render("  "+i18n.T("↓ más abajo")))
	}
	lines = append(lines, "")
	install := i18n.T("Instalar")
	if miss := m.missing(); len(miss) > 0 {
		install = i18n.Tf("Instalar (falta: %s)", strings.Join(miss, ", "))
	}
	if m.cursor == m.installIndex() {
		lines = append(lines, row(t, true, w, install, "enter"))
	} else {
		lines = append(lines, row(t, false, w, lipgloss.NewStyle().Foreground(t.accent).Bold(true).Render(install), ""))
	}
	return strings.Join(lines, "\n")
}

func (m Model) viewText(t theme) string {
	w := m.contentWidth()
	it := m.item()
	accent := lipgloss.NewStyle().Foreground(t.accent).Bold(true)
	dim := lipgloss.NewStyle().Foreground(t.dim).Width(w)
	lines := []string{accent.Render(i18n.T(it.title))}
	switch it.field {
	case fieldHostname:
		lines = append(lines, dim.Render(i18n.T("Así se va a llamar tu computadora en la red.")))
	case fieldUsername:
		lines = append(lines, dim.Render(i18n.T("Tu usuario para entrar. Va a poder administrar el sistema con pkexec.")))
	case fieldPassword:
		if m.pwFirst == "" {
			lines = append(lines, dim.Render(i18n.T("La vas a usar para entrar y cuando cactus pida permisos.")))
		} else {
			lines = append(lines, dim.Render(i18n.T("Escribila otra vez para confirmarla.")))
		}
	}
	box := lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(t.dim).Padding(0, 1).Width(w - 2)
	lines = append(lines, "", box.Render(m.input.View()))
	if m.inputErr != "" {
		lines = append(lines, "", lipgloss.NewStyle().Foreground(t.accent2).Width(w).Render(m.inputErr))
	}
	return strings.Join(lines, "\n")
}

func (m Model) viewPicker(t theme) string {
	c := m.category()
	w := m.contentWidth()
	lines := []string{lipgloss.NewStyle().Foreground(t.accent).Bold(true).Render(i18n.T(c.Title))}
	if c.Help != "" {
		lines = append(lines, lipgloss.NewStyle().Foreground(t.dim).Width(w).Render(i18n.T(c.Help)))
	}
	if c.Multi {
		lines = append(lines, lipgloss.NewStyle().Foreground(t.dim).Render(i18n.T("Podés marcar varias.")))
	}
	if c.Filter {
		lines = append(lines, "", lipgloss.NewStyle().Foreground(t.text).Render(i18n.T("Buscar: "))+
			lipgloss.NewStyle().Foreground(t.accent).Render(m.filter+"▏"))
	}
	lines = append(lines, "")

	opts := m.visibleOptions()
	if len(opts) == 0 {
		lines = append(lines, lipgloss.NewStyle().Foreground(t.dim).Render("  "+i18n.T("Nada coincide con la búsqueda.")))
		if len(c.Options) == 0 {
			lines[len(lines)-1] = lipgloss.NewStyle().Foreground(t.accent2).Width(w).Render("  " + i18n.T("No hay opciones disponibles."))
		}
		return strings.Join(lines, "\n")
	}
	perRow := 1
	for _, o := range opts {
		if o.Desc != "" {
			perRow = 2
			break
		}
	}
	from, to := window(len(opts), m.pcursor, m.listRows(len(lines))/perRow)
	if from > 0 {
		lines = append(lines, lipgloss.NewStyle().Foreground(t.dim).Render("  "+i18n.T("↑ más arriba")))
	}
	for i := from; i < to; i++ {
		o := opts[i]
		mark := t.radioOff
		if c.Multi {
			mark = t.checkOff
		}
		if m.pending[o.ID] {
			mark = t.radioOn
			if c.Multi {
				mark = t.checkOn
			}
		}
		lines = append(lines, row(t, m.pcursor == i, w, mark+" "+i18n.T(o.Label), ""))
		if o.Desc != "" {
			pad := strings.Repeat(" ", lipgloss.Width(t.marker)+lipgloss.Width(mark)+1)
			lines = append(lines, pad+lipgloss.NewStyle().Foreground(t.dim).Render(truncate(i18n.T(o.Desc), w-len([]rune(pad)))))
		}
	}
	if to < len(opts) {
		lines = append(lines, lipgloss.NewStyle().Foreground(t.dim).Render("  "+i18n.T("↓ más abajo")))
	}
	return strings.Join(lines, "\n")
}

func (m Model) viewConfirm(t theme) string {
	w := m.contentWidth()
	accent := lipgloss.NewStyle().Foreground(t.accent).Bold(true)
	warn := lipgloss.NewStyle().Foreground(t.accent2).Width(w)
	dim := lipgloss.NewStyle().Foreground(t.dim).Width(w)
	text := lipgloss.NewStyle().Foreground(t.text).Width(w)

	if miss := m.missing(); len(miss) > 0 {
		return strings.Join([]string{
			accent.Render(i18n.T("Todavía no se puede instalar")),
			"",
			warn.Render(i18n.Tf("Falta completar: %s.", strings.Join(miss, ", "))),
		}, "\n")
	}

	p := m.buildPlan(m.sel)
	lines := []string{accent.Render(i18n.T("Listo para instalar")), ""}
	if m.opts.Fresh {
		user, host := first(m.sel[fieldUsername]), first(m.sel[fieldHostname])
		lines = append(lines, text.Render(i18n.Tf("Sistema: Arch Linux para %s en el equipo %s, %s, %s.",
			user, host, m.valueLabel(m.catByID("language")), strings.ReplaceAll(first(m.sel["timezone"]), "_", " "))))
	}
	lines = append(lines, "", text.Render(i18n.Tf("Paquetes de los repos oficiales: %d", len(p.Repo))))
	if len(p.AUR) > 0 {
		lines = append(lines, text.Render(i18n.Tf("Paquetes de AUR: %d (%s)", len(p.AUR), strings.Join(p.AUR, ", "))))
	}
	for _, n := range p.Notes {
		lines = append(lines, "", warn.Render(n))
	}
	if !m.opts.Fresh {
		lines = append(lines, "", dim.Render(i18n.T("Para instalar se usa pkexec: te va a pedir tu contraseña. Nada se ejecuta con sudo.")))
		return strings.Join(lines, "\n")
	}

	disk := first(m.sel["disk"])
	label := disk
	if d, ok := m.diskByPath(disk); ok {
		label = d.Path
		if d.Model != "" {
			label += ", " + d.Model
		}
		label += " (" + d.SizeLabel() + ")"
	}
	box := lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(t.accent2).Padding(0, 1).Width(w - 2)
	lines = append(lines, "",
		lipgloss.NewStyle().Foreground(t.accent2).Bold(true).Width(w).Render(i18n.Tf("Se va a borrar todo el disco %s.", label)),
		dim.Render(i18n.Tf("No se puede deshacer. Escribí %s y apretá enter para empezar.", ConfirmWord)),
		box.Render(m.input.View()),
	)
	return strings.Join(lines, "\n")
}

func (m Model) catByID(id string) catalog.Category {
	for _, c := range m.cats {
		if c.ID == id {
			return c
		}
	}
	return catalog.Category{}
}

func first(v []string) string {
	if len(v) == 0 {
		return ""
	}
	return v[0]
}

// renderLogo dibuja logoPixels con medios bloques: el píxel de arriba va
// como color de letra de "▀" y el de abajo como fondo.
func renderLogo(t theme) string {
	var lines []string
	for y := 0; y+1 < len(logoPixels); y += 2 {
		top, bottom := []rune(logoPixels[y]), []rune(logoPixels[y+1])
		var b strings.Builder
		for x := range top {
			tc, tok := t.logoColors[top[x]]
			bc, bok := t.logoColors[bottom[x]]
			switch {
			case tok && bok && tc == bc:
				b.WriteString(lipgloss.NewStyle().Foreground(tc).Render("█"))
			case tok && bok:
				b.WriteString(lipgloss.NewStyle().Foreground(tc).Background(bc).Render("▀"))
			case tok:
				b.WriteString(lipgloss.NewStyle().Foreground(tc).Render("▀"))
			case bok:
				b.WriteString(lipgloss.NewStyle().Foreground(bc).Render("▄"))
			default:
				b.WriteString(" ")
			}
		}
		lines = append(lines, b.String())
	}
	return strings.Join(lines, "\n")
}
