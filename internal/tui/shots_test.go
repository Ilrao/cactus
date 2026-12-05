package tui

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/Oarrrr/cactus/internal/plan"
	"github.com/Oarrrr/cactus/internal/progress"
)

// TestScreenshots arma las pantallas del instalador con colores y las
// guarda como HTML en $CACTUS_SHOTS, para las capturas de la
// documentación (scripts/docs-shots.sh las pasa a PNG). Sin la variable
// no hace nada.
func TestScreenshots(t *testing.T) {
	dir := os.Getenv("CACTUS_SHOTS")
	if dir == "" {
		t.Skip("CACTUS_SHOTS no está: no se generan capturas")
	}
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	os.MkdirAll(dir, 0o755)

	size := func(m Model) Model { m.width, m.height = 100, 46; return m }
	pixel := func(m Model) Model {
		s := cloneSel(m.sel)
		s["style"] = []string{"pixel-art"}
		m.sel = s
		return m
	}
	shots := map[string]string{}
	add := func(name, title string, v string) { shots[name] = render(title, v) }

	m := size(newModel())
	add("tui-menu-m3", "cactus install", m.View())
	add("tui-picker-terminal", "cactus install", press(moveTo(m, "terminal"), "enter").View())
	add("tui-picker-ide", "cactus install", press(moveTo(m, "ide"), "enter").View())
	add("tui-picker-tuna", "cactus install", press(moveTo(m, "tuna"), "enter").View())
	mp := pixel(m)
	add("tui-menu-pixel", "cactus install", mp.View())
	add("tui-picker-style-pixel", "cactus install", press(moveTo(mp, "style"), "enter").View())
	confirm := m
	confirm.cursor = confirm.installIndex()
	add("tui-confirm", "cactus install", press(confirm, "enter").View())

	f := size(freshModel())
	add("tui-fresh-menu", "cactus (ISO)", f.View())
	add("tui-fresh-timezone", "cactus (ISO)", press(moveTo(f, "timezone"), "enter").View())
	add("tui-fresh-disk", "cactus (ISO)", press(moveTo(f, "disk"), "enter").View())
	add("tui-fresh-user", "cactus (ISO)", press(moveTo(f, fieldUsername), "enter").View())

	for _, style := range []string{"m3-expressive", "pixel-art"} {
		tr := progress.Existing(42, 6, 1, 20)
		tr.Feed(progress.Marker + " phase repo")
		tr.Feed("Packages (42) ghostty-1.2 niri-26.04 quickshell-0.3.2")
		for i := 1; i <= 30; i++ {
			tr.Feed(fmt.Sprintf(" pkg%d downloading...", i))
		}
		for i := 1; i <= 17; i++ {
			tr.Feed(fmt.Sprintf("(%d/42) installing pkg%d", i, i))
		}
		p := NewProgress(style, "Instalando cactus en CachyOS", "~/.local/state/cactus/install.log", tr, nil, nil)
		p.width, p.height, p.showLog = 100, 34, true
		p.log = []string{"(15/42) installing quickshell", "(16/42) installing niri", "(17/42) installing ghostty"}
		add("tui-progress-"+style, "cactus install", p.View())
	}

	for name, page := range shots {
		if err := os.WriteFile(filepath.Join(dir, name+".html"), []byte(page), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("%d capturas en %s", len(shots), dir)
	_ = plan.Defaults
}

var sgr = regexp.MustCompile(`\x1b\[([0-9;]*)m`)

// render pasa la salida de la TUI (con códigos de color) a una página con
// una ventana de terminal.
func render(title, view string) string {
	view = trim(view)
	var b strings.Builder
	fg, bg, bold := "", "", false
	last := 0
	flush := func(s string) {
		if s == "" {
			return
		}
		var css []string
		if fg != "" {
			css = append(css, "color:"+fg)
		}
		if bg != "" {
			css = append(css, "background:"+bg)
		}
		if bold {
			css = append(css, "font-weight:700")
		}
		if len(css) == 0 {
			b.WriteString(html.EscapeString(s))
			return
		}
		fmt.Fprintf(&b, `<span style="%s">%s</span>`, strings.Join(css, ";"), html.EscapeString(s))
	}
	for _, loc := range sgr.FindAllStringSubmatchIndex(view, -1) {
		flush(view[last:loc[0]])
		last = loc[1]
		codes := strings.Split(view[loc[2]:loc[3]], ";")
		for i := 0; i < len(codes); i++ {
			n, _ := strconv.Atoi(codes[i])
			switch {
			case n == 0:
				fg, bg, bold = "", "", false
			case n == 1:
				bold = true
			case n == 22:
				bold = false
			case n == 39:
				fg = ""
			case n == 49:
				bg = ""
			case (n == 38 || n == 48) && i+4 < len(codes) && codes[i+1] == "2":
				r, _ := strconv.Atoi(codes[i+2])
				g, _ := strconv.Atoi(codes[i+3])
				bl, _ := strconv.Atoi(codes[i+4])
				c := fmt.Sprintf("#%02x%02x%02x", r, g, bl)
				if n == 38 {
					fg = c
				} else {
					bg = c
				}
				i += 4
			}
		}
	}
	flush(view[last:])
	return `<!doctype html><html><head><meta charset="utf-8"><style>
body{margin:0;background:transparent;padding:0;display:inline-block}
.win{background:#121413;border-radius:14px;box-shadow:0 0 0 1px #2a2f2b;overflow:hidden;display:inline-block}
.bar{height:36px;display:flex;align-items:center;gap:8px;padding:0 14px;background:#1b1f1c;color:#9aa39c;font:13px 'JetBrains Mono',monospace}
.dot{width:12px;height:12px;border-radius:6px;background:#38403a}
.t{margin-left:10px}
pre{margin:0;padding:20px 26px;font:15px/1.2 'JetBrains Mono','DejaVu Sans Mono',monospace;color:#dfe5dc}
</style></head><body><div class="win"><div class="bar"><span class="dot"></span><span class="dot"></span><span class="dot"></span><span class="t">` +
		html.EscapeString(title) + `</span></div><pre>` + b.String() + `</pre></div></body></html>`
}

// trim saca las filas vacías de arriba y de abajo y el margen de la
// izquierda que comparten todas (la TUI se centra en la terminal).
func trim(view string) string {
	lines := strings.Split(view, "\n")
	plain := func(l string) string { return sgr.ReplaceAllString(l, "") }
	for len(lines) > 0 && strings.TrimSpace(plain(lines[0])) == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && strings.TrimSpace(plain(lines[len(lines)-1])) == "" {
		lines = lines[:len(lines)-1]
	}
	indent := -1
	for _, l := range lines {
		p := plain(l)
		if strings.TrimSpace(p) == "" {
			continue
		}
		if n := len(p) - len(strings.TrimLeft(p, " ")); indent < 0 || n < indent {
			indent = n
		}
	}
	for i, l := range lines {
		// Saca indent espacios del principio, saltando los códigos de color.
		var out strings.Builder
		n, j := indent, 0
		for n > 0 && j < len(l) {
			if loc := sgr.FindStringIndex(l[j:]); loc != nil && loc[0] == 0 {
				out.WriteString(l[j : j+loc[1]])
				j += loc[1]
				continue
			}
			if l[j] != ' ' {
				break
			}
			n--
			j++
		}
		out.WriteString(l[j:])
		lines[i] = strings.TrimRight(out.String(), " ")
	}
	return strings.Join(lines, "\n")
}
