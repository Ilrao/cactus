package setup

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oarpy/cactus/internal/plan"
)

func TestAgentsStep(t *testing.T) {
	e, _ := testEnv(t, plan.Selection{"agents": {"claude-code", "opencode"}})
	installed := false
	e.LookPath = func(n string) (string, error) {
		if n == "claude" && !installed {
			return "", errors.New("no")
		}
		return "/usr/bin/" + n, nil
	}
	e.InstallClaudeCode = func(context.Context) error { installed = true; return nil }
	acts, err := agentsStep(context.Background(), e)
	if err != nil {
		t.Fatal(err)
	}
	if !installed || !strings.Contains(strings.Join(acts, "\n"), "Claude Code instalado") {
		t.Errorf("no instaló Claude Code: %v", acts)
	}
	for _, p := range []string{".claude/CLAUDE.md", ".claude/skills/cactus-system/SKILL.md", ".claude/agents/cactus-explorer.md",
		".config/opencode/AGENTS.md", ".agents/skills/cactus-niri/SKILL.md", ".config/opencode/agents/cactus-reviewer.md", ".config/opencode/opencode.json"} {
		read(t, filepath.Join(e.Home, p)) // falla si no está
	}
	if !strings.Contains(read(t, filepath.Join(e.Home, ".config/opencode/opencode.json")), "engram") {
		t.Error("OpenCode sin Engram")
	}

	none, _ := testEnv(t, plan.Selection{})
	if acts, _ := agentsStep(context.Background(), none); acts[0] != "No se eligieron agentes de código" {
		t.Error(acts)
	}
}
