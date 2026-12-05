package desktop

import (
	"context"
	"os/exec"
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

// ShellIPC llama a una función de cactushell (`qs -c cactus ipc call ...`)
// y devuelve lo que responde. Falla si la shell no está corriendo.
var ShellIPC = func(ctx context.Context, target, function string) (string, error) {
	out, err := exec.CommandContext(ctx, "qs", "-c", "cactus", "ipc", "call", target, function).Output()
	return strings.TrimSpace(string(out)), err
}

// swaylock se puede reemplazar en las pruebas.
var swaylock = func(ctx context.Context, args ...string) error {
	return run(ctx, "swaylock", args...)
}

// Lock bloquea la pantalla con la de cactushell. Si la shell no está
// corriendo, usa swaylock con los colores del tema.
func Lock(ctx context.Context, palette string) error {
	if _, err := ShellIPC(ctx, "lock", "lock"); err == nil {
		return nil
	}
	p, ok := theme.Palettes[palette]
	if !ok {
		p = theme.Palettes["cactus-noche"]
	}
	return swaylock(ctx, lockArgs(p)...)
}

// Locked informa si la pantalla está bloqueada, por cactushell o por swaylock.
func Locked(ctx context.Context) bool {
	if out, err := ShellIPC(ctx, "lock", "isLocked"); err == nil && out == "true" {
		return true
	}
	return exec.CommandContext(ctx, "pgrep", "-x", "swaylock").Run() == nil
}
