package desktop

import (
	"context"
	"strings"

	"github.com/Ilrao/cactus/internal/theme"
)

// lockArgs arma los argumentos de swaylock con los colores de la paleta.
func lockArgs(p theme.Palette) []string {
	h := func(c string) string { return strings.TrimPrefix(c, "#") }
	return []string{
		"--daemonize",
		"--ignore-empty-password",
		"--show-failed-attempts",
		"--color", h(p.Background),
		"--inside-color", h(p.Background),
		"--ring-color", h(p.Selection),
		"--key-hl-color", h(p.Cursor),
		"--bs-hl-color", h(p.ANSI[5]),
		"--ring-wrong-color", h(p.ANSI[1]),
		"--inside-wrong-color", h(p.Background),
		"--ring-ver-color", h(p.Cursor),
		"--inside-ver-color", h(p.Background),
		"--text-color", h(p.Foreground),
		"--text-ver-color", h(p.Foreground),
		"--text-wrong-color", h(p.ANSI[1]),
		"--line-uses-inside",
		"--separator-color", "00000000",
	}
}

// Lock bloquea la pantalla con swaylock y los colores del tema.
func Lock(ctx context.Context, palette string) error {
	p, ok := theme.Palettes[palette]
	if !ok {
		p = theme.Palettes["cactus-noche"]
	}
	return run(ctx, "swaylock", lockArgs(p)...)
}
