package setup

import (
	"context"
	"path/filepath"

	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/tuna"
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
	out := []string{i18n.Tf("%s ya existía: no se toca", e.rel(path))}
	if created {
		out = []string{i18n.Tf("Configuración de Tuna en %s", e.rel(path))}
	}

	if choice != "claude" && choice != "both" {
		return out, nil
	}
	if _, err := e.LookPath("claude"); err == nil {
		return append(out, i18n.T("Claude Code ya está instalado")), nil
	}
	if e.InstallClaudeCode == nil {
		return out, nil
	}
	if err := e.InstallClaudeCode(ctx); err != nil {
		return out, i18n.Errorf("no se pudo instalar Claude Code: %w", err)
	}
	return append(out, i18n.T("Claude Code instalado. Para que Tuna use tu suscripción, abrí una terminal, ejecutá claude e iniciá sesión con tu cuenta")), nil
}
