package setup

import (
	"context"
	"path/filepath"

	"github.com/Ilrao/cactus/internal/tuna"
)

// tunaProvider traduce la elección del instalador a tuna.toml.
func tunaProvider(choice string) string {
	switch choice {
	case "local":
		return "ollama"
	case "claude":
		return "claude"
	}
	return "auto"
}

// tunaStep crea tuna.toml si no existe. Si ya existe no lo toca: es un
// archivo para que el usuario lo edite.
func tunaStep(_ context.Context, e Env) ([]string, error) {
	path := filepath.Join(e.ConfigDir, "cactus", "tuna.toml")
	created, err := createIfMissing(path, tuna.DefaultConfigFile(tunaProvider(first(e.chosen("tuna")))))
	if err != nil {
		return nil, err
	}
	if created {
		return []string{"Configuración de Tuna en " + e.rel(path)}, nil
	}
	return []string{e.rel(path) + " ya existía: no se toca"}, nil
}
