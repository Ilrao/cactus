package setup

import (
	"context"

	"github.com/oarpy/cactus/internal/agents"
)

// agentsStep instala el kit de cactus (orquestador, skills, subagentes y la
// memoria de Engram) en los agentes de código elegidos. Claude Code no tiene
// paquete oficial: se instala acá con el instalador de Anthropic, como para
// Tuna.
func agentsStep(ctx context.Context, e Env) ([]string, error) {
	chosen := e.chosen("agents")
	if len(chosen) == 0 {
		return []string{"No se eligieron agentes de código"}, nil
	}
	var out []string
	if e.has("agents", "claude-code") {
		if _, err := e.LookPath("claude"); err != nil && e.InstallClaudeCode != nil {
			if err := e.InstallClaudeCode(ctx); err != nil {
				out = append(out, "No se pudo instalar Claude Code: "+err.Error())
			} else {
				out = append(out, "Claude Code instalado: abrí una terminal, ejecutá claude e iniciá sesión con tu cuenta")
			}
		}
	}
	acts, err := agents.ApplyAll(ctx, e.agentsEnv(), chosen)
	return append(out, acts...), err
}

func (e Env) agentsEnv() agents.Env {
	return agents.Env{Home: e.Home, LookPath: e.LookPath, Run: e.Run}
}
