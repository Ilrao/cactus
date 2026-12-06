package agents

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/oarpy/cactus/internal/i18n"
)

// Engram es la memoria compartida de los agentes: un solo binario de Go con
// SQLite en ~/.engram, que habla MCP por stdio (engram mcp). El perfil
// "agent" deja afuera las herramientas de administración (borrar, juntar
// proyectos).
const (
	EngramBin    = "engram"
	EngramServer = "engram"
)

// EngramArgs son los argumentos del servidor MCP.
var EngramArgs = []string{"mcp", "--tools=agent"}

type mcpKind int

const (
	mcpClaude   mcpKind = iota // claude mcp add --scope user
	mcpJSON                    // { <key>: { engram: { command, args } } }
	mcpOpenCode                // { mcp: { servers: { engram: { type: local, command: [...] } } } }
	mcpCodex                   // [mcp_servers.engram] en config.toml
)

type mcpConfig struct {
	kind    mcpKind
	file    string // relativo al home
	key     string // mcpJSON: dónde van los servidores
	copilot bool   // Copilot CLI pide type local y la lista de herramientas
}

// engramCommand es la ruta de engram si está, o el nombre (lo resuelve el
// PATH del agente cuando se instale).
func (e Env) engramCommand() string {
	if p, err := e.bin(EngramBin); err == nil {
		return p
	}
	return EngramBin
}

// register agrega Engram a la configuración del agente. Si ya hay un
// servidor "engram" no lo toca: puede ser del usuario o de engram setup.
func (m mcpConfig) register(ctx context.Context, e Env, a Agent) (string, error) {
	cmd := e.engramCommand()
	switch m.kind {
	case mcpClaude:
		return registerClaude(ctx, e, cmd)
	case mcpCodex:
		return registerCodex(e, m.file, cmd)
	case mcpOpenCode:
		entry := map[string]any{"type": "local", "command": append([]string{cmd}, EngramArgs...)}
		return registerJSON(e, m.file, entry, func(root map[string]any) map[string]any {
			mcp := child(root, "mcp")
			// Una config vieja (V1) pone los servidores directo en mcp.
			if _, v2 := mcp["servers"]; !v2 && len(mcp) > 0 {
				return mcp
			}
			return child(mcp, "servers")
		})
	default:
		entry := map[string]any{"command": cmd, "args": EngramArgs}
		if m.copilot {
			entry = map[string]any{"type": "local", "command": cmd, "args": EngramArgs, "tools": []string{"*"}}
		}
		return registerJSON(e, m.file, entry, func(root map[string]any) map[string]any {
			return child(root, m.key)
		})
	}
}

// registerClaude usa el propio CLI de Claude Code: ~/.claude.json guarda
// también el estado de la app y no conviene escribirlo a mano.
func registerClaude(ctx context.Context, e Env, cmd string) (string, error) {
	claude, err := e.bin("claude")
	if err != nil {
		return i18n.T("Memoria: Claude Code todavía no está instalado; corré cactus agents apply cuando lo esté"), nil
	}
	if e.Run == nil {
		return "", nil
	}
	if e.Run(ctx, claude, "mcp", "get", EngramServer) == nil {
		return i18n.T("Memoria: Claude Code ya tenía Engram"), nil
	}
	args := append([]string{"mcp", "add", "--transport", "stdio", "--scope", "user", EngramServer, "--", cmd}, EngramArgs...)
	if err := e.Run(ctx, claude, args...); err != nil {
		return "", i18n.Errorf("no se pudo agregar Engram a Claude Code: %w", err)
	}
	return i18n.T("Memoria: Engram en Claude Code"), nil
}

// registerCodex agrega la tabla [mcp_servers.engram] al final de
// config.toml, sin reescribir el resto.
func registerCodex(e Env, rel, cmd string) (string, error) {
	path := e.abs(rel)
	b, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return "", err
	}
	old := string(b)
	for _, l := range strings.Split(old, "\n") {
		if t := strings.TrimSpace(l); t == "[mcp_servers.engram]" || t == `[mcp_servers."engram"]` {
			return i18n.Tf("Memoria: %s ya tenía Engram", e.rel(path)), nil
		}
	}
	quoted := make([]string, len(EngramArgs))
	for i, a := range EngramArgs {
		quoted[i] = tomlString(a)
	}
	table := fmt.Sprintf("[mcp_servers.engram]\ncommand = %s\nargs = [%s]\n", tomlString(cmd), strings.Join(quoted, ", "))
	content := table
	if strings.TrimSpace(old) != "" {
		content = strings.TrimRight(old, "\n") + "\n\n# Memoria compartida (cactus)\n" + table
	}
	if _, err := writeFile(path, content); err != nil {
		return "", err
	}
	return i18n.Tf("Memoria: Engram en %s", e.rel(path)), nil
}

// registerJSON agrega la entrada de Engram a un archivo JSON. Si el archivo
// no se puede leer como JSON (por ejemplo, tiene comentarios), no lo toca.
func registerJSON(e Env, rel string, entry map[string]any, servers func(map[string]any) map[string]any) (string, error) {
	path := e.abs(rel)
	root := map[string]any{}
	b, err := os.ReadFile(path)
	switch {
	case err == nil && len(bytes.TrimSpace(b)) > 0:
		if err := json.Unmarshal(b, &root); err != nil {
			return "", i18n.Errorf("%s no es JSON puro (¿tiene comentarios?): agregá a mano el servidor engram (%s %s)", e.rel(path), EngramBin, strings.Join(EngramArgs, " "))
		}
	case err != nil && !os.IsNotExist(err):
		return "", err
	}
	s := servers(root)
	if _, ok := s[EngramServer]; ok {
		return i18n.Tf("Memoria: %s ya tenía Engram", e.rel(path)), nil
	}
	s[EngramServer] = entry
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(root); err != nil {
		return "", err
	}
	if _, err := writeFile(path, out.String()); err != nil {
		return "", err
	}
	return i18n.Tf("Memoria: Engram en %s", e.rel(path)), nil
}

// child devuelve el objeto m[k], creándolo si falta (o si no era un objeto).
func child(m map[string]any, k string) map[string]any {
	if c, ok := m[k].(map[string]any); ok {
		return c
	}
	c := map[string]any{}
	m[k] = c
	return c
}
