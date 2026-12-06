// Package agents instala el kit de cactus en los agentes de código que elige
// el usuario (Claude Code, Codex, Gemini CLI, OpenCode…): las instrucciones
// del orquestador, las skills, los subagentes y la memoria compartida con
// Engram (github.com/Gentleman-Programming/engram).
//
// El kit vive en kit/ (Markdown) y es uno solo para todos los agentes; cada
// agente lo recibe en sus rutas y en su formato.
package agents

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
)

//go:embed kit
var kitFS embed.FS

// Skill es una skill en el formato abierto de Agent Skills: una carpeta con
// SKILL.md (frontmatter name y description).
type Skill struct {
	Name    string
	Content string // SKILL.md completo
}

// Subagent es un subagente del kit. Cada agente lo escribe en su formato.
type Subagent struct {
	Name        string
	Description string
	ReadOnly    bool   // no debe cambiar nada (investigar, revisar)
	Prompt      string // el cuerpo: sus instrucciones
}

// Kit es todo lo que cactus le da a un agente.
type Kit struct {
	Orchestrator string // instrucciones globales: reglas de cactus y cómo delegar
	Skills       []Skill
	Subagents    []Subagent
}

// LoadKit lee el kit embebido.
func LoadKit() (Kit, error) {
	var k Kit
	b, err := kitFS.ReadFile("kit/orchestrator.md")
	if err != nil {
		return k, err
	}
	k.Orchestrator = strings.TrimSpace(string(b))

	skills, err := fs.Glob(kitFS, "kit/skills/*/SKILL.md")
	if err != nil {
		return k, err
	}
	sort.Strings(skills)
	for _, p := range skills {
		b, err := kitFS.ReadFile(p)
		if err != nil {
			return k, err
		}
		meta, _, err := frontmatter(string(b))
		if err != nil {
			return k, fmt.Errorf("%s: %w", p, err)
		}
		name := path.Base(path.Dir(p))
		if meta["name"] != name {
			return k, fmt.Errorf("%s: el name (%q) tiene que ser el nombre de la carpeta", p, meta["name"])
		}
		k.Skills = append(k.Skills, Skill{Name: name, Content: string(b)})
	}

	subs, err := fs.Glob(kitFS, "kit/agents/*.md")
	if err != nil {
		return k, err
	}
	sort.Strings(subs)
	for _, p := range subs {
		b, err := kitFS.ReadFile(p)
		if err != nil {
			return k, err
		}
		meta, body, err := frontmatter(string(b))
		if err != nil {
			return k, fmt.Errorf("%s: %w", p, err)
		}
		k.Subagents = append(k.Subagents, Subagent{
			Name:        meta["name"],
			Description: meta["description"],
			ReadOnly:    meta["readonly"] == "true",
			Prompt:      strings.TrimSpace(body),
		})
	}
	return k, nil
}

// frontmatter separa el encabezado YAML simple (clave: valor, una por línea)
// del cuerpo de un Markdown.
func frontmatter(s string) (map[string]string, string, error) {
	rest, ok := strings.CutPrefix(s, "---\n")
	if !ok {
		return nil, "", fmt.Errorf("falta el frontmatter")
	}
	head, body, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		return nil, "", fmt.Errorf("el frontmatter no se cierra")
	}
	meta := map[string]string{}
	for _, l := range strings.Split(head, "\n") {
		k, v, ok := strings.Cut(l, ":")
		if !ok {
			continue
		}
		meta[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	for _, k := range []string{"name", "description"} {
		if meta[k] == "" {
			return nil, "", fmt.Errorf("falta %s", k)
		}
	}
	return meta, body, nil
}
