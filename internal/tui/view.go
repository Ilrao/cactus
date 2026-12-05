package tui

import (
	"fmt"
	"strings"

	"github.com/Ilrao/cactus/internal/catalog"
	"github.com/charmbracelet/lipgloss"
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
	page := lipgloss.JoinVertical(lipgloss.Left, m.header(t), "", panel, "", m.footer(t))
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, page)
}

func (m Model) header(t theme) string {
	logo := renderLogo(t)
	name := m.distro.Name
	if name == "" {
		name = "tu sistema"
	}
	text := lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.NewStyle().Foreground(t.text).Bold(true).Render("cactus"),
		lipgloss.NewStyle().Foreground(t.dim).Render("Instalador para "+name),
	)
	return lipgloss.JoinHorizontal(lipgloss.Center, logo, "   ", text)
}

func (m Model) footer(t theme) string {
	key := lipgloss.NewStyle().Foreground(t.accent).Bold(true)
	dim := lipgloss.NewStyle().Foreground(t.dim)
	var keys [][2]string
	switch m.screen {
	case screenMenu:
		keys = [][2]string{{"↑↓", "moverse"}, {"enter", "cambiar"}, {"i", "instalar"}, {"q", "salir"}}
	case screenPicker:
		if m.category().Multi {
			keys = [][2]string{{"↑↓", "moverse"}, {"espacio", "marcar"}, {"enter", "listo"}, {"esc", "volver sin cambios"}}
		} else {
			keys = [][2]string{{"↑↓", "moverse"}, {"enter", "elegir"}, {"esc", "volver sin cambios"}}
		}
	case screenConfirm:
		keys = [][2]string{{"enter", "instalar"}, {"esc", "volver"}}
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
			labels = append(labels, o.Label)
		}
	}
	if len(labels) == 0 {
		return "Ninguno"
	}
	return strings.Join(labels, ", ")
}

func (m Model) viewMenu(t theme) string {
	w := m.contentWidth()
	title := lipgloss.NewStyle().Foreground(t.accent).Bold(true).Render("Elegí cómo querés tu escritorio")
	sub := lipgloss.NewStyle().Foreground(t.dim).Render("Todo viene con una opción elegida: podés instalar directo o cambiar lo que quieras.")
	lines := []string{title, lipgloss.NewStyle().Width(w).Render(sub), ""}
	for i, c := range catalog.Categories {
		lines = append(lines, row(t, m.cursor == i, w, c.Title, m.valueLabel(c)))
	}
	lines = append(lines, "")
	install := "Instalar"
	if m.cursor == m.installRow() {
		lines = append(lines, row(t, true, w, install, "enter"))
	} else {
		lines = append(lines, row(t, false, w, lipgloss.NewStyle().Foreground(t.accent).Bold(true).Render(install), ""))
	}
	return strings.Join(lines, "\n")
}

func (m Model) viewPicker(t theme) string {
	c := m.category()
	w := m.contentWidth()
	lines := []string{lipgloss.NewStyle().Foreground(t.accent).Bold(true).Render(c.Title)}
	if c.Help != "" {
		lines = append(lines, lipgloss.NewStyle().Foreground(t.dim).Width(w).Render(c.Help))
	}
	if c.Multi {
		lines = append(lines, lipgloss.NewStyle().Foreground(t.dim).Render("Podés marcar varias."))
	}
	lines = append(lines, "")
	for i, o := range c.Options {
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
		lines = append(lines, row(t, m.pcursor == i, w, mark+" "+o.Label, ""))
		if o.Desc != "" {
			pad := strings.Repeat(" ", lipgloss.Width(t.marker)+lipgloss.Width(mark)+1)
			lines = append(lines, pad+lipgloss.NewStyle().Foreground(t.dim).Render(truncate(o.Desc, w-len([]rune(pad)))))
		}
	}
	return strings.Join(lines, "\n")
}

func (m Model) viewConfirm(t theme) string {
	w := m.contentWidth()
	p := m.buildPlan(m.sel)
	accent := lipgloss.NewStyle().Foreground(t.accent).Bold(true)
	dim := lipgloss.NewStyle().Foreground(t.dim).Width(w)
	text := lipgloss.NewStyle().Foreground(t.text).Width(w)

	lines := []string{accent.Render("Listo para instalar"), ""}
	lines = append(lines, text.Render(fmt.Sprintf("De los repos oficiales (%d): %s", len(p.Repo), strings.Join(p.Repo, ", "))))
	if len(p.AUR) > 0 {
		lines = append(lines, "", text.Render(fmt.Sprintf("De AUR (%d): %s", len(p.AUR), strings.Join(p.AUR, ", "))))
	}
	for _, n := range p.Notes {
		lines = append(lines, "", lipgloss.NewStyle().Foreground(t.accent2).Width(w).Render(n))
	}
	lines = append(lines, "", dim.Render("Para instalar se usa pkexec: te va a pedir tu contraseña. Nada se ejecuta con sudo."))
	return strings.Join(lines, "\n")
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
