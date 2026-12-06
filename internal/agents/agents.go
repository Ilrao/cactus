package agents

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/oarpy/cactus/internal/i18n"
)

// Agent describe dónde guarda cada agente sus cosas, todo dentro del home
// del usuario (rutas relativas a él). Las rutas salen de la documentación
// oficial de cada uno.
type Agent struct {
	ID    string // el de la categoría "agents" del catálogo
	Label string
	Bin   string // el programa que lo corre
	// Instructions es el archivo de instrucciones globales: cactus agrega su
	// bloque (entre marcas) sin tocar el resto. Con OwnInstructions el archivo
	// es solo de cactus.
	Instructions    string
	OwnInstructions bool
	Skills          string // carpeta de skills ("" = no tiene)
	Subagents       string // carpeta de subagentes ("" = no tiene)
	// Subagent arma el archivo de un subagente: nombre y contenido.
	Subagent func(Subagent) (string, string)
	// MCP registra el servidor de Engram.
	MCP mcpConfig
}

// SharedSkills es la carpeta común de Agent Skills que leen Codex, Gemini
// CLI, OpenCode, Qwen Code y Kiro.
const SharedSkills = ".agents/skills"

// All son los agentes que cactus sabe configurar, en el orden del catálogo.
var All = []Agent{
	{
		ID: "claude-code", Label: "Claude Code", Bin: "claude",
		Instructions: ".claude/CLAUDE.md",
		Skills:       ".claude/skills",
		Subagents:    ".claude/agents",
		Subagent:     claudeSubagent,
		MCP:          mcpConfig{kind: mcpClaude},
	},
	{
		ID: "codex", Label: "Codex", Bin: "codex",
		Instructions: ".codex/AGENTS.md",
		Skills:       SharedSkills,
		Subagents:    ".codex/agents",
		Subagent:     codexSubagent,
		MCP:          mcpConfig{kind: mcpCodex, file: ".codex/config.toml"},
	},
	{
		ID: "gemini", Label: "Gemini CLI", Bin: "gemini",
		Instructions: ".gemini/GEMINI.md",
		Skills:       SharedSkills,
		Subagents:    ".gemini/agents",
		Subagent:     plainSubagent(".md"),
		MCP:          mcpConfig{kind: mcpJSON, file: ".gemini/settings.json", key: "mcpServers"},
	},
	{
		ID: "opencode", Label: "OpenCode", Bin: "opencode",
		Instructions: ".config/opencode/AGENTS.md",
		Skills:       SharedSkills,
		Subagents:    ".config/opencode/agents",
		Subagent:     openCodeSubagent,
		MCP:          mcpConfig{kind: mcpOpenCode, file: ".config/opencode/opencode.json"},
	},
	{
		ID: "qwen", Label: "Qwen Code", Bin: "qwen",
		Instructions: ".qwen/QWEN.md",
		Skills:       SharedSkills,
		Subagents:    ".qwen/agents",
		Subagent:     plainSubagent(".md"),
		MCP:          mcpConfig{kind: mcpJSON, file: ".qwen/settings.json", key: "mcpServers"},
	},
	{
		ID: "copilot", Label: "GitHub Copilot CLI", Bin: "copilot",
		Instructions: ".copilot/copilot-instructions.md",
		Skills:       ".copilot/skills",
		Subagents:    ".copilot/agents",
		Subagent:     plainSubagent(".agent.md"),
		MCP:          mcpConfig{kind: mcpJSON, file: ".copilot/mcp-config.json", key: "mcpServers", copilot: true},
	},
	{
		ID: "kiro", Label: "Kiro CLI", Bin: "kiro-cli",
		Instructions: ".kiro/steering/cactus.md", OwnInstructions: true,
		Skills:    SharedSkills,
		Subagents: ".kiro/agents",
		Subagent:  plainSubagent(".md"),
		MCP:       mcpConfig{kind: mcpJSON, file: ".kiro/settings/mcp.json", key: "mcpServers"},
	},
}

// ByID busca un agente.
func ByID(id string) (Agent, bool) {
	for _, a := range All {
		if a.ID == id {
			return a, true
		}
	}
	return Agent{}, false
}

// Env es lo que necesita Apply. En las pruebas apunta a un home temporal.
type Env struct {
	Home     string
	LookPath func(name string) (string, error)
	// Run corre un programa (claude mcp add). nil = no se corre nada.
	Run func(ctx context.Context, name string, args ...string) error
}

func (e Env) abs(rel string) string { return filepath.Join(e.Home, rel) }

func (e Env) rel(p string) string {
	if r, err := filepath.Rel(e.Home, p); err == nil && !strings.HasPrefix(r, "..") {
		return "~/" + r
	}
	return p
}

// Begin y End marcan el bloque de cactus en las instrucciones del usuario.
const (
	Begin = "<!-- cactus:begin (lo escribe cactus agents apply; tus notas van fuera de este bloque) -->"
	End   = "<!-- cactus:end -->"
)

// Apply instala el kit en un agente. Sigue aunque falle una parte y junta
// los errores: conviene dejar configurado todo lo posible.
func Apply(ctx context.Context, e Env, a Agent, k Kit) ([]string, error) {
	var out []string
	var errs []error
	note := func(msg string, err error) {
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", a.Label, err))
		} else if msg != "" {
			out = append(out, msg)
		}
	}

	// Orquestador: instrucciones globales.
	p := e.abs(a.Instructions)
	var changed bool
	var err error
	if a.OwnInstructions {
		changed, err = writeFile(p, k.Orchestrator+"\n")
	} else {
		changed, err = setBlock(p, k.Orchestrator)
	}
	note(done(changed, i18n.Tf("Orquestador en %s", e.rel(p)), i18n.Tf("%s ya estaba al día", e.rel(p))), err)

	// Skills.
	if a.Skills != "" {
		n := 0
		for _, s := range k.Skills {
			c, err := writeFile(filepath.Join(e.abs(a.Skills), s.Name, "SKILL.md"), s.Content)
			if err != nil {
				note("", err)
				break
			}
			if c {
				n++
			}
		}
		dir := e.rel(e.abs(a.Skills))
		note(done(n > 0, i18n.Tf("%d skills en %s", len(k.Skills), dir), i18n.Tf("Skills de %s al día", dir)), nil)
	}

	// Subagentes.
	if a.Subagents != "" && a.Subagent != nil {
		n := 0
		for _, s := range k.Subagents {
			name, content := a.Subagent(s)
			c, err := writeFile(filepath.Join(e.abs(a.Subagents), name), content)
			if err != nil {
				note("", err)
				break
			}
			if c {
				n++
			}
		}
		dir := e.rel(e.abs(a.Subagents))
		note(done(n > 0, i18n.Tf("%d subagentes en %s", len(k.Subagents), dir), i18n.Tf("Subagentes de %s al día", dir)), nil)
	}

	// Memoria.
	msg, err := a.MCP.register(ctx, e, a)
	note(msg, err)

	return out, errors.Join(errs...)
}

// Installed dice si el programa del agente está.
func (e Env) Installed(a Agent) bool {
	_, err := e.bin(a.Bin)
	return err == nil
}

// bin busca un programa en el PATH y, si no, en ~/.local/bin (donde dejan
// sus binarios los instaladores oficiales, que puede no estar en el PATH del
// instalador).
func (e Env) bin(name string) (string, error) {
	if e.LookPath != nil {
		if p, err := e.LookPath(name); err == nil {
			return p, nil
		}
	}
	p := filepath.Join(e.Home, ".local", "bin", name)
	if st, err := os.Stat(p); err == nil && !st.IsDir() && st.Mode()&0o111 != 0 {
		return p, nil
	}
	return "", i18n.Errorf("%s no está instalado", name)
}

// setBlock pone el texto entre Begin y End en un archivo del usuario: si el
// bloque ya está, lo reemplaza; si no, lo agrega al final. Lo demás no se toca.
func setBlock(path, text string) (bool, error) {
	b, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return false, err
	}
	old := string(b)
	block := Begin + "\n" + text + "\n" + End
	var content string
	i := strings.Index(old, Begin)
	j := strings.Index(old, End)
	switch {
	case i >= 0 && j > i:
		content = old[:i] + block + old[j+len(End):]
	case strings.TrimSpace(old) == "":
		content = block + "\n"
	default:
		content = strings.TrimRight(old, "\n") + "\n\n" + block + "\n"
	}
	return writeFile(path, content)
}

// writeFile escribe un archivo creando las carpetas; false si ya tenía eso.
// Conserva los permisos de un archivo que ya existía.
func writeFile(path, content string) (bool, error) {
	mode := os.FileMode(0o644)
	if st, err := os.Stat(path); err == nil {
		mode = st.Mode().Perm()
		if old, err := os.ReadFile(path); err == nil && string(old) == content {
			return false, nil
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}
	return true, os.WriteFile(path, []byte(content), mode)
}

func done(changed bool, msg, unchanged string) string {
	if changed {
		return msg
	}
	return unchanged
}

// yamlString escribe un texto como cadena de YAML (las de JSON son YAML válido).
func yamlString(s string) string {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	return strings.TrimSpace(b.String())
}

// ApplyAll instala el kit en varios agentes por ID.
func ApplyAll(ctx context.Context, e Env, ids []string) ([]string, error) {
	k, err := LoadKit()
	if err != nil {
		return nil, err
	}
	var out []string
	var errs []error
	for _, id := range ids {
		a, ok := ByID(id)
		if !ok {
			errs = append(errs, i18n.Errorf("agente desconocido: %s", id))
			continue
		}
		if !e.Installed(a) {
			out = append(out, i18n.Tf("%s: todavía no está instalado; el kit queda listo para cuando lo esté", a.Label))
		}
		acts, err := Apply(ctx, e, a, k)
		for _, l := range acts {
			out = append(out, a.Label+": "+l)
		}
		if err != nil {
			errs = append(errs, err)
		}
	}
	return out, errors.Join(errs...)
}

// State es cómo está un agente en esta compu.
type State struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	Installed bool   `json:"installed"`
	Kit       bool   `json:"kit"`    // tiene las instrucciones de cactus
	Memory    bool   `json:"memory"` // tiene Engram en su configuración de MCP
}

// Status revisa todos los agentes. La memoria de Claude Code no se puede
// leer sin correr claude, así que se cuenta si tiene el kit.
func Status(e Env) []State {
	var out []State
	for _, a := range All {
		s := State{ID: a.ID, Label: a.Label, Installed: e.Installed(a)}
		b, err := os.ReadFile(e.abs(a.Instructions))
		s.Kit = err == nil && (a.OwnInstructions || strings.Contains(string(b), Begin))
		if a.MCP.kind == mcpClaude {
			s.Memory = s.Kit
		} else if b, err := os.ReadFile(e.abs(a.MCP.file)); err == nil {
			s.Memory = strings.Contains(string(b), EngramServer)
		}
		out = append(out, s)
	}
	return out
}
