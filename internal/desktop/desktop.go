// Package desktop tiene las acciones de escritorio que se abren con los
// atajos de Niri: menú de energía, bloqueo y fondo de pantalla.
//
// Mientras no exista cactushell, los menús usan fuzzel en modo dmenu.
package desktop

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// dmenu muestra opciones con fuzzel y devuelve la elegida ("" si se cerró).
func dmenu(ctx context.Context, prompt string, options []string) (string, error) {
	cmd := exec.CommandContext(ctx, "fuzzel", "--dmenu", "--prompt", prompt, "--lines", fmt.Sprint(len(options)))
	cmd.Stdin = strings.NewReader(strings.Join(options, "\n") + "\n")
	out, err := cmd.Output()
	if err != nil {
		// fuzzel sale con error si se cierra sin elegir.
		if _, ok := err.(*exec.ExitError); ok {
			return "", nil
		}
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func run(ctx context.Context, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}
