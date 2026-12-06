package agents

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/oarpy/cactus/internal/catalog"
)

func testEnv(t *testing.T) (Env, *[][]string) {
	t.Helper()
	home := t.TempDir()
	var calls [][]string
	added := false
	return Env{
		Home:     home,
		LookPath: func(n string) (string, error) { return "/usr/bin/" + n, nil },
		Run: func(_ context.Context, name string, args ...string) error {
			calls = append(calls, append([]string{name}, args...))
			if len(args) > 1 && args[1] == "get" && !added {
				return errors.New("no existe")
			}
			added = added || (len(args) > 1 && args[1] == "add")
			return nil
		},
	}, &calls
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func write(t *testing.T, path, content string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestKit(t *testing.T) {
	k, err := LoadKit()
	if err != nil {
		t.Fatal(err)
	}
	if len(k.Skills) < 5 || len(k.Subagents) < 4 || k.Orchestrator == "" {
		t.Fatalf("kit incompleto: %d skills, %d subagentes", len(k.Skills), len(k.Subagents))
	}
	// Agent Skills: nombres en minúsculas con guiones, y cada skill y
	// subagente nombrado en el orquestador tiene que existir.
	valid := regexp.MustCompile(`^cactus-[a-z0-9-]+$`)
	names := map[string]bool{}
	for _, s := range k.Skills {
		names[s.Name] = true
		if !valid.MatchString(s.Name) {
			t.Errorf("nombre de skill inválido: %s", s.Name)
		}
		meta, _, _ := frontmatter(s.Content)
		// El SKILL.md va tal cual: la descripción tiene que ser YAML válido sin comillas.
		if d := meta["description"]; strings.Contains(d, ": ") || strings.ContainsAny(d[:1], `"'[{&*!|>%@`+"`") {
			t.Errorf("%s: la descripción no es un valor simple de YAML: %q", s.Name, d)
		}
		if len(meta["description"]) > 1024 {
			t.Errorf("%s: descripción de más de 1024 caracteres", s.Name)
		}
	}
	for _, s := range k.Subagents {
		names[s.Name] = true
		if !valid.MatchString(s.Name) {
			t.Errorf("nombre de subagente inválido: %s", s.Name)
		}
		if strings.Contains(s.Prompt, "'''") {
			t.Errorf("%s: el prompt no puede tener ''' (rompe el TOML de Codex)", s.Name)
		}
	}
	for _, m := range regexp.MustCompile("`(cactus-[a-z-]+)`").FindAllStringSubmatch(k.Orchestrator+strings.Join(prompts(k), ""), -1) {
		if !names[m[1]] {
			t.Errorf("se nombra %s y no existe", m[1])
		}
	}
	for _, s := range k.Skills {
		if !strings.Contains(k.Orchestrator, "`"+s.Name+"`") {
			t.Errorf("el orquestador no menciona la skill %s", s.Name)
		}
	}
}

func prompts(k Kit) []string {
	var out []string
	for _, s := range k.Subagents {
		out = append(out, s.Prompt)
	}
	return out
}

func TestApplyEveryAgent(t *testing.T) {
	k, err := LoadKit()
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range All {
		t.Run(a.ID, func(t *testing.T) {
			e, _ := testEnv(t)
			acts, err := Apply(context.Background(), e, a, k)
			if err != nil {
				t.Fatal(err)
			}
			if len(acts) == 0 {
				t.Fatal("no hizo nada")
			}
			if got := read(t, e.abs(a.Instructions)); !strings.Contains(got, "orquestador") {
				t.Errorf("faltan las instrucciones:\n%s", got)
			}
			for _, s := range k.Skills {
				if _, err := os.Stat(filepath.Join(e.abs(a.Skills), s.Name, "SKILL.md")); err != nil {
					t.Error(err)
				}
			}
			for _, s := range k.Subagents {
				name, content := a.Subagent(s)
				got := read(t, filepath.Join(e.abs(a.Subagents), name))
				if got != content || !strings.Contains(got, s.Description) {
					t.Errorf("subagente %s mal escrito", name)
				}
			}
			// La segunda vez no cambia nada.
			again, err := Apply(context.Background(), e, a, k)
			if err != nil {
				t.Fatal(err)
			}
			for _, l := range again {
				if !strings.Contains(l, "al día") && !strings.Contains(l, "ya tenía") {
					t.Errorf("la segunda vez cambió algo: %s", l)
				}
			}
		})
	}
}

func TestInstructionsKeepUserText(t *testing.T) {
	e, _ := testEnv(t)
	a, _ := ByID("codex")
	p := e.abs(a.Instructions)
	write(t, p, "# Mis reglas\n\nUsá tabs.\n")
	if _, err := Apply(context.Background(), e, a, Kit{Orchestrator: "versión 1"}); err != nil {
		t.Fatal(err)
	}
	write(t, p, read(t, p)+"\nNota de abajo.\n")
	if _, err := Apply(context.Background(), e, a, Kit{Orchestrator: "versión 2"}); err != nil {
		t.Fatal(err)
	}
	got := read(t, p)
	want := "# Mis reglas\n\nUsá tabs.\n\n" + Begin + "\nversión 2\n" + End + "\n\nNota de abajo.\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestMCPJSONKeepsUserServers(t *testing.T) {
	e, _ := testEnv(t)
	a, _ := ByID("gemini")
	p := e.abs(a.MCP.file)
	write(t, p, `{"theme": "Dracula", "mcpServers": {"github": {"command": "gh-mcp"}}}`)
	if _, err := Apply(context.Background(), e, a, Kit{}); err != nil {
		t.Fatal(err)
	}
	var got struct {
		Theme      string
		McpServers map[string]struct {
			Command string
			Args    []string
		}
	}
	if err := json.Unmarshal([]byte(read(t, p)), &got); err != nil {
		t.Fatal(err)
	}
	if got.Theme != "Dracula" || got.McpServers["github"].Command != "gh-mcp" {
		t.Errorf("se perdió la config del usuario: %+v", got)
	}
	if en := got.McpServers["engram"]; en.Command != "/usr/bin/engram" || strings.Join(en.Args, " ") != "mcp --tools=agent" {
		t.Errorf("engram mal: %+v", en)
	}

	// Uno propio del usuario no se pisa.
	write(t, p, `{"mcpServers": {"engram": {"command": "/opt/engram", "args": ["mcp"]}}}`)
	Apply(context.Background(), e, a, Kit{})
	if !strings.Contains(read(t, p), "/opt/engram") {
		t.Error("pisó el engram del usuario")
	}
}

func TestMCPJSONWithComments(t *testing.T) {
	e, _ := testEnv(t)
	a, _ := ByID("qwen")
	p := e.abs(a.MCP.file)
	orig := "{\n  // mío\n  \"model\": \"qwen3\"\n}\n"
	write(t, p, orig)
	_, err := Apply(context.Background(), e, a, Kit{})
	if err == nil || !strings.Contains(err.Error(), "a mano") {
		t.Errorf("tenía que avisar: %v", err)
	}
	if read(t, p) != orig {
		t.Error("tocó un archivo que no pudo leer")
	}
}

func TestMCPOpenCode(t *testing.T) {
	a, _ := ByID("opencode")
	for name, c := range map[string]struct{ before, path string }{
		"nuevo": {"", "mcp.servers.engram"},
		"v2":    {`{"mcp": {"servers": {"x": {"type": "local", "command": ["x"]}}}}`, "mcp.servers.engram"},
		"v1":    {`{"mcp": {"x": {"type": "local", "command": ["x"], "enabled": true}}}`, "mcp.engram"},
	} {
		t.Run(name, func(t *testing.T) {
			e, _ := testEnv(t)
			p := e.abs(a.MCP.file)
			if c.before != "" {
				write(t, p, c.before)
			}
			if _, err := Apply(context.Background(), e, a, Kit{}); err != nil {
				t.Fatal(err)
			}
			var root map[string]any
			json.Unmarshal([]byte(read(t, p)), &root)
			var v any = root
			for _, k := range strings.Split(c.path, ".") {
				v = v.(map[string]any)[k]
			}
			cmd := v.(map[string]any)["command"].([]any)
			if v.(map[string]any)["type"] != "local" || cmd[0] != "/usr/bin/engram" || cmd[1] != "mcp" {
				t.Errorf("engram mal: %v", v)
			}
		})
	}
}

func TestMCPCodex(t *testing.T) {
	e, _ := testEnv(t)
	a, _ := ByID("codex")
	p := e.abs(a.MCP.file)
	write(t, p, "model = \"gpt-5\"\n")
	Apply(context.Background(), e, a, Kit{})
	Apply(context.Background(), e, a, Kit{})
	got := read(t, p)
	want := "model = \"gpt-5\"\n\n# Memoria compartida (cactus)\n[mcp_servers.engram]\ncommand = \"/usr/bin/engram\"\nargs = [\"mcp\", \"--tools=agent\"]\n"
	if got != want {
		t.Errorf("got:\n%s", got)
	}
}

func TestMCPClaude(t *testing.T) {
	e, calls := testEnv(t)
	a, _ := ByID("claude-code")
	if _, err := Apply(context.Background(), e, a, Kit{}); err != nil {
		t.Fatal(err)
	}
	want := "/usr/bin/claude mcp add --transport stdio --scope user engram -- /usr/bin/engram mcp --tools=agent"
	if len(*calls) != 2 || strings.Join((*calls)[1], " ") != want {
		t.Errorf("calls: %v", *calls)
	}

	// Sin Claude Code instalado no corre nada y no es un error.
	e.LookPath = func(string) (string, error) { return "", errors.New("no") }
	*calls = nil
	if _, err := Apply(context.Background(), e, a, Kit{}); err != nil || len(*calls) != 0 {
		t.Errorf("err %v, calls %v", err, *calls)
	}
}

func TestSubagentFormats(t *testing.T) {
	s := Subagent{Name: "cactus-x", Description: `Revisa "todo": rápido`, ReadOnly: true, Prompt: "Hacé esto."}
	_, claude := claudeSubagent(s)
	if !strings.Contains(claude, "description: \"Revisa \\\"todo\\\": rápido\"\n") || !strings.Contains(claude, "disallowedTools: Write") {
		t.Errorf("claude:\n%s", claude)
	}
	_, oc := openCodeSubagent(s)
	if !strings.Contains(oc, "mode: subagent") || !strings.Contains(oc, "effect: deny") || strings.Contains(oc, "name:") {
		t.Errorf("opencode:\n%s", oc)
	}
	name, codex := codexSubagent(s)
	if name != "cactus-x.toml" || !strings.Contains(codex, "developer_instructions = '''\nHacé esto.\n'''") {
		t.Errorf("codex:\n%s", codex)
	}
	if name, _ := plainSubagent(".agent.md")(s); name != "cactus-x.agent.md" {
		t.Error(name)
	}
}

// Cada opción de la categoría "agents" del catálogo tiene su agente acá.
func TestCatalogAgents(t *testing.T) {
	for _, c := range catalog.Categories {
		if c.ID != "agents" {
			continue
		}
		if len(c.Options) != len(All) {
			t.Errorf("el catálogo tiene %d agentes y cactus sabe configurar %d", len(c.Options), len(All))
		}
		for i, o := range c.Options {
			if a, ok := ByID(o.ID); !ok || All[i].ID != o.ID || a.Label != o.Label {
				t.Errorf("%s no coincide con el catálogo", o.ID)
			}
		}
		return
	}
	t.Fatal("falta la categoría agents")
}
