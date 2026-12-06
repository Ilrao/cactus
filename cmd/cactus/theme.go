package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/oarpy/cactus/internal/catalog"
	"github.com/oarpy/cactus/internal/desktop"
	"github.com/oarpy/cactus/internal/greeter"
	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/plan"
	"github.com/oarpy/cactus/internal/setup"
	"github.com/oarpy/cactus/internal/theme"
)

func themePath() string { return filepath.Join(configDir(), "cactus", "theme.toml") }

// userEnv es el Env de setup con la selección guardada (para saber la
// terminal); sin selección, igual sirve.
func userEnv() (setup.Env, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return setup.Env{}, err
	}
	env := setup.SystemEnv(home)
	if path, err := selectionPath(); err == nil {
		if sel, err := plan.Load(path); err == nil {
			env.Sel = sel
		}
	}
	return env, nil
}

func userWallpapers() (desktop.Wallpapers, error) {
	env, err := userEnv()
	if err != nil {
		return desktop.Wallpapers{}, err
	}
	return desktop.Wallpapers{
		Dir:        filepath.Join(env.Home, "Pictures", "Wallpapers"),
		BuiltinDir: filepath.Join(env.DataDir, "cactus", "wallpapers"),
		State:      filepath.Join(env.ConfigDir, "cactus", "wallpaper"),
	}, nil
}

// applyTheme aplica el tema guardado y muestra qué hizo.
func applyTheme(ctx context.Context) error {
	env, err := userEnv()
	if err != nil {
		return err
	}
	failed := 0
	for _, r := range setup.ApplyTheme(ctx, env) {
		if r.Err != nil {
			failed++
			fmt.Fprintf(os.Stderr, "✗ %s: %v\n", i18n.T(r.Step), r.Err)
			continue
		}
		for _, a := range r.Actions {
			fmt.Printf("✓ %s: %s\n", i18n.T(r.Step), a)
		}
	}
	if failed > 0 {
		return i18n.New("no se pudo aplicar todo el tema")
	}
	return nil
}

func onOff(v string) (bool, error) {
	switch v {
	case "on":
		return true, nil
	case "off":
		return false, nil
	}
	return false, i18n.Errorf("usá on u off, no %q", v)
}

// themeCmd: cactus theme list [--json] | set [--style s] [--palette p] [--terminal on|off] [--apps on|off] [--rgb on|off].
func themeCmd(ctx context.Context, args []string) error {
	sub := "list"
	if len(args) > 0 {
		sub, args = args[0], args[1:]
	}
	s, _ := theme.LoadSettings(themePath())
	switch sub {
	case "list":
		type style struct {
			ID    string `json:"id"`
			Label string `json:"label"`
			Desc  string `json:"desc"`
		}
		out := struct {
			Styles   []style         `json:"styles"`
			Palettes []theme.Palette `json:"palettes"`
			Current  theme.Settings  `json:"current"`
			// Greeter: none (sin la pantalla de inicio de cactus), ok (sigue
			// al tema sin contraseña) o needs-auth (falta autorizarla una vez).
			Greeter string `json:"greeter"`
		}{Current: s, Greeter: greeter.ThemeState("")}
		for _, c := range catalog.Categories {
			if c.ID == "style" {
				for _, o := range c.Options {
					out.Styles = append(out.Styles, style{o.ID, o.Label, o.Desc})
				}
			}
		}
		for _, name := range theme.Order {
			out.Palettes = append(out.Palettes, theme.Palettes[name])
		}
		// "Del fondo", si hay un fondo del que sacar colores.
		if env, err := userEnv(); err == nil {
			fondo := setup.ResolvePalette(env, theme.Settings{Style: s.Style, Palette: theme.FromWallpaper})
			if fondo.Name == theme.FromWallpaper {
				out.Palettes = append(out.Palettes, fondo)
			}
		}
		if len(args) > 0 && args[0] == "--json" {
			return printJSON(out)
		}
		fmt.Print(i18n.Tf("Estilo: %s, paleta: %s\n\nEstilos:\n", s.Style, s.Palette))
		for _, st := range out.Styles {
			fmt.Printf("  %-14s %s\n", st.ID, i18n.T(st.Label))
		}
		fmt.Println(i18n.T("Paletas:"))
		for _, p := range out.Palettes {
			fmt.Printf("  %-14s %s\n", p.Name, i18n.T(p.Label))
		}
		return nil
	case "set":
		fs := flag.NewFlagSet("theme set", flag.ContinueOnError)
		style := fs.String("style", string(s.Style), i18n.T("estilo"))
		palette := fs.String("palette", s.Palette, i18n.T("paleta (o fondo)"))
		term := fs.String("terminal", "", i18n.T("aplicar a la terminal: on u off"))
		apps := fs.String("apps", "", i18n.T("aplicar a las apps GTK: on u off"))
		lights := fs.String("rgb", "", i18n.T("aplicar a las luces: on u off"))
		greet := fs.String("greeter", "", i18n.T("aplicar a la pantalla de inicio: on u off"))
		if err := fs.Parse(args); err != nil {
			return err
		}
		s.Style, s.Palette = theme.Style(*style), *palette
		for _, o := range []struct {
			v   string
			dst *bool
		}{{*term, &s.ApplyTerminal}, {*apps, &s.ApplyApps}, {*lights, &s.ApplyRGB}, {*greet, &s.ApplyGreeter}} {
			if o.v == "" {
				continue
			}
			b, err := onOff(o.v)
			if err != nil {
				return err
			}
			*o.dst = b
		}
		if err := s.Valid(); err != nil {
			return err
		}
		if err := s.Save(themePath()); err != nil {
			return err
		}
		return applyTheme(ctx)
	}
	return i18n.New("uso: cactus theme list [--json] | set [--style s] [--palette p] [--terminal on|off] [--apps on|off] [--rgb on|off] [--greeter on|off]")
}

// wallpaperCmd: cactus wallpaper pick | list [--json] | set <imagen> | restore.
func wallpaperCmd(ctx context.Context, args []string) error {
	w, err := userWallpapers()
	if err != nil {
		return err
	}
	_, pal := theme.Current(themePath())
	switch {
	case len(args) == 1 && args[0] == "pick":
		return w.Pick(ctx, pal)
	case len(args) == 1 && args[0] == "restore":
		return w.Restore()
	case len(args) >= 1 && args[0] == "list":
		items, err := w.Items(pal)
		if err != nil {
			return err
		}
		if len(args) > 1 && args[1] == "--json" {
			return printJSON(struct {
				Dir   string         `json:"dir"`
				Items []desktop.Item `json:"items"`
			}{w.Dir, items})
		}
		for _, it := range items {
			mark := " "
			if it.Current {
				mark = "*"
			}
			fmt.Printf("%s %s  %s\n", mark, it.Name, it.Path)
		}
		return nil
	case len(args) == 2 && args[0] == "set":
		abs, err := filepath.Abs(args[1])
		if err != nil {
			return err
		}
		if err := w.Set(abs); err != nil {
			return err
		}
		// Con la paleta "Del fondo", los colores siguen al fondo nuevo.
		if s, _ := theme.LoadSettings(themePath()); s.Palette == theme.FromWallpaper {
			return applyTheme(ctx)
		}
		return nil
	}
	return i18n.New("uso: cactus wallpaper pick | list [--json] | set <imagen> | restore")
}
