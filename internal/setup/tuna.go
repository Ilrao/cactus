package setup

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/Oarrrr/cactus/internal/tuna"
)

// tunaProvider traduce la elección del instalador a tuna.toml.
func tunaProvider(choice string) string {
	switch choice {
	case "local":
		return "ollama"
	case "claude":
		return "claude-code"
	}
	return "auto"
}

// tunaStep crea tuna.toml si no existe (si ya existe no lo toca: es para
// que el usuario lo edite) e instala Claude Code si Tuna lo va a usar.
func tunaStep(ctx context.Context, e Env) ([]string, error) {
	choice := first(e.chosen("tuna"))
	path := filepath.Join(e.ConfigDir, "cactus", "tuna.toml")
	created, err := createIfMissing(path, tuna.DefaultConfigFile(tunaProvider(choice)))
	if err != nil {
		return nil, err
	}
	out := []string{e.rel(path) + " ya existía: no se toca"}
	if created {
		out = []string{"Configuración de Tuna en " + e.rel(path)}
	}

	if choice != "claude" && choice != "both" {
		return out, nil
	}
	if _, err := e.LookPath("claude"); err == nil {
		return append(out, "Claude Code ya está instalado"), nil
	}
	if e.InstallClaudeCode == nil {
		return out, nil
	}
	if err := e.InstallClaudeCode(ctx); err != nil {
		return out, fmt.Errorf("no se pudo instalar Claude Code: %w", err)
	}
	return append(out, "Claude Code instalado. Para que Tuna use tu suscripción, abrí una terminal, ejecutá claude e iniciá sesión con tu cuenta"), nil
}
