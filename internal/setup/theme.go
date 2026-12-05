package setup

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/Ilrao/cactus/internal/theme"
)

// themeStep guarda el tema elegido y aplica sus colores a la terminal.
func themeStep(_ context.Context, e Env) ([]string, error) {
	style := theme.MaterialExpressive
	if s := e.chosen("style"); len(s) > 0 {
		style = theme.Style(s[0])
	}
	pal := theme.DefaultPalette(style)

	var out []string
	cfg := filepath.Join(e.ConfigDir, "cactus", "theme.toml")
	changed, err := writeFile(cfg, fmt.Sprintf("# Tema de cactus. Lo lee cactushell.\nstyle = %q\npalette = %q\n", style, pal.Name))
	if err != nil {
		return nil, err
	}
	out = append(out, done(changed, "Tema guardado en "+e.rel(cfg), "El tema ya estaba guardado")...)

	term := e.chosen("terminal")
	if len(term) == 0 {
		return out, nil
	}
	acts, err := terminalColors(e, term[0], pal)
	return append(out, acts...), err
}

func hex(c string) string { return strings.TrimPrefix(c, "#") }

// terminalColors escribe los colores en un archivo propio de cactus y lo
// incluye desde la configuración de la terminal.
func terminalColors(e Env, term string, p theme.Palette) ([]string, error) {
	dir := filepath.Join(e.ConfigDir, term)
	var (
		file, content, mainCfg, include string
		prepend                         bool
	)
	switch term {
	case "ghostty":
		file = filepath.Join(dir, "cactus.conf")
		var b strings.Builder
		fmt.Fprintf(&b, "background = %s\nforeground = %s\ncursor-color = %s\nselection-background = %s\n", p.Background, p.Foreground, p.Cursor, p.Selection)
		for i, c := range p.ANSI {
			fmt.Fprintf(&b, "palette = %d=%s\n", i, c)
		}
		content = b.String()
		mainCfg, include = filepath.Join(dir, "config"), "config-file = cactus.conf"
	case "kitty":
		file = filepath.Join(dir, "cactus.conf")
		var b strings.Builder
		fmt.Fprintf(&b, "background %s\nforeground %s\ncursor %s\nselection_background %s\n", p.Background, p.Foreground, p.Cursor, p.Selection)
		for i, c := range p.ANSI {
			fmt.Fprintf(&b, "color%d %s\n", i, c)
		}
		content = b.String()
		mainCfg, include = filepath.Join(dir, "kitty.conf"), "include cactus.conf"
	case "foot":
		file = filepath.Join(dir, "cactus.ini")
		var b strings.Builder
		fmt.Fprintf(&b, "[colors]\nbackground=%s\nforeground=%s\ncursor=%s %s\nselection-background=%s\n", hex(p.Background), hex(p.Foreground), hex(p.Background), hex(p.Cursor), hex(p.Selection))
		for i, c := range p.ANSI[:8] {
			fmt.Fprintf(&b, "regular%d=%s\n", i, hex(c))
		}
		for i, c := range p.ANSI[8:] {
			fmt.Fprintf(&b, "bright%d=%s\n", i, hex(c))
		}
		content = b.String()
		// include va en la sección principal: tiene que estar antes de
		// cualquier [sección], por eso se agrega al principio.
		mainCfg, include, prepend = filepath.Join(dir, "foot.ini"), "include="+file, true
	case "alacritty":
		file = filepath.Join(dir, "cactus.toml")
		names := []string{"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white"}
		var b strings.Builder
		fmt.Fprintf(&b, "[colors.primary]\nbackground = %q\nforeground = %q\n\n[colors.cursor]\ncursor = %q\n\n[colors.selection]\nbackground = %q\n\n[colors.normal]\n", p.Background, p.Foreground, p.Cursor, p.Selection)
		for i, n := range names {
			fmt.Fprintf(&b, "%s = %q\n", n, p.ANSI[i])
		}
		b.WriteString("\n[colors.bright]\n")
		for i, n := range names {
			fmt.Fprintf(&b, "%s = %q\n", n, p.ANSI[i+8])
		}
		content = b.String()
		mainCfg = filepath.Join(dir, "alacritty.toml")
	default:
		return []string{"La terminal " + term + " no tiene colores de cactus todavía"}, nil
	}

	changed, err := writeFile(file, content)
	if err != nil {
		return nil, err
	}
	out := done(changed, "Colores de "+term+" en "+e.rel(file), "Los colores de "+term+" ya estaban al día")

	if term == "alacritty" {
		// En TOML no se puede agregar una línea suelta sin romper el
		// archivo: solo se crea si no existe.
		created, err := createIfMissing(mainCfg, fmt.Sprintf("[general]\nimport = [%q]\n", file))
		if err != nil {
			return out, err
		}
		if !created && !fileContains(mainCfg, "cactus.toml") {
			out = append(out, "Ya tenés "+e.rel(mainCfg)+": agregá "+e.rel(file)+" a general.import para usar los colores")
		}
		return out, nil
	}

	added, err := ensureLine(mainCfg, include, prepend)
	if err != nil {
		return out, err
	}
	if added {
		out = append(out, "Incluido desde "+e.rel(mainCfg))
	}
	return out, nil
}
