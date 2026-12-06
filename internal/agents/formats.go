package agents

import (
	"fmt"
	"strings"
)

// Formatos de subagentes de cada agente. Todos son Markdown con frontmatter
// salvo Codex (TOML).

// claudeSubagent: ~/.claude/agents/<nombre>.md. Los de solo lectura no
// tienen las herramientas que escriben archivos.
func claudeSubagent(s Subagent) (string, string) {
	var b strings.Builder
	fmt.Fprintf(&b, "---\nname: %s\ndescription: %s\n", s.Name, yamlString(s.Description))
	if s.ReadOnly {
		b.WriteString("disallowedTools: Write, Edit, NotebookEdit\n")
	}
	b.WriteString("---\n\n" + s.Prompt + "\n")
	return s.Name + ".md", b.String()
}

// plainSubagent: name y description (Gemini CLI, Qwen Code, Copilot CLI, Kiro).
func plainSubagent(ext string) func(Subagent) (string, string) {
	return func(s Subagent) (string, string) {
		return s.Name + ext, fmt.Sprintf("---\nname: %s\ndescription: %s\n---\n\n%s\n", s.Name, yamlString(s.Description), s.Prompt)
	}
}

// openCodeSubagent: ~/.config/opencode/agents/<nombre>.md con mode subagent.
// El nombre sale del archivo; los de solo lectura no pueden editar.
func openCodeSubagent(s Subagent) (string, string) {
	var b strings.Builder
	fmt.Fprintf(&b, "---\ndescription: %s\nmode: subagent\n", yamlString(s.Description))
	if s.ReadOnly {
		b.WriteString("permissions:\n  - action: edit\n    resource: \"*\"\n    effect: deny\n")
	}
	b.WriteString("---\n\n" + s.Prompt + "\n")
	return s.Name + ".md", b.String()
}

// codexSubagent: ~/.codex/agents/<nombre>.toml con name, description y
// developer_instructions.
func codexSubagent(s Subagent) (string, string) {
	return s.Name + ".toml", fmt.Sprintf("name = %s\ndescription = %s\ndeveloper_instructions = '''\n%s\n'''\n",
		tomlString(s.Name), tomlString(s.Description), s.Prompt)
}

// tomlString escribe una cadena básica de TOML (las comillas y barras de JSON
// valen igual).
func tomlString(s string) string { return yamlString(s) }
