package tuna

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/oarpy/cactus/internal/i18n"
)

// ClaudeCodeSession usa el binario oficial de Claude Code en modo sin
// interfaz (claude -p) con la suscripción del usuario (Pro, Max…). El login
// lo hace el usuario con `claude`; cactus nunca toca sus credenciales.
//
// Las herramientas propias de Claude Code se apagan (--tools ""): Tuna solo
// puede actuar con las de cactus, que llegan por MCP.
type ClaudeCodeSession struct {
	agent     *Agent
	bin       string // ruta de claude
	cactusBin string // ruta de cactus, para el servidor MCP
	model     string // "" usa el modelo por defecto de la cuenta
	sessionID string
	// Locked es el modo de pantalla bloqueada: el servidor MCP solo da
	// herramientas de lectura y la conversación no se guarda ni se retoma.
	Locked bool
	// Memory es la ruta de engram: si está, Tuna recuerda entre
	// conversaciones con la misma memoria que los agentes de código. Nunca
	// con la pantalla bloqueada (cualquiera podría preguntar por lo guardado).
	Memory string
	// OnTool se llama con cada herramienta que usa Claude, para mostrarla.
	OnTool func(name string, input json.RawMessage)
}

// ErrUnavailable indica que el backend no se puede usar ahora (no está
// instalado, falta iniciar sesión, se terminó el límite del plan o no hay
// conexión). Con provider = "auto" se pasa al modelo local.
var ErrUnavailable error = unavailableError{}

// unavailableError se traduce al mostrarse, no al arrancar.
type unavailableError struct{}

func (unavailableError) Error() string { return i18n.T("backend no disponible") }

func NewClaudeCodeSession(agent *Agent, bin, cactusBin, model string) *ClaudeCodeSession {
	if bin == "" {
		bin = "claude"
	}
	return &ClaudeCodeSession{agent: agent, bin: bin, cactusBin: cactusBin, model: model, OnTool: agent.OnTool}
}

func (s *ClaudeCodeSession) Provider() string { return i18n.T("Claude Code (tu suscripción)") }

// mcpTools son los nombres que Claude Code les da a las herramientas de cactus.
func (s *ClaudeCodeSession) mcpTools() []string {
	var out []string
	for _, t := range s.agent.Tools {
		out = append(out, "mcp__cactus__"+t.Name)
	}
	return out
}

// args arma la línea de comandos de claude para un pedido.
func (s *ClaudeCodeSession) args(text string) []string {
	mcpArgs := []string{"tuna", "mcp"}
	if s.Locked {
		mcpArgs = append(mcpArgs, "--locked")
	}
	servers := map[string]any{
		"cactus": map[string]any{"command": s.cactusBin, "args": mcpArgs},
	}
	allowed := s.mcpTools()
	system := s.agent.System
	if s.Memory != "" && !s.Locked {
		servers["engram"] = map[string]any{"command": s.Memory, "args": []string{"mcp", "--tools=agent"}}
		allowed = append(allowed, "mcp__engram")
		system += MemoryPrompt
	}
	mcp, _ := json.Marshal(map[string]any{"mcpServers": servers})
	args := []string{
		"-p", text,
		"--output-format", "stream-json", "--verbose",
		"--tools", "",
		"--mcp-config", string(mcp), "--strict-mcp-config",
		"--allowedTools", strings.Join(allowed, ","),
		"--system-prompt", system,
	}
	if s.model != "" {
		args = append(args, "--model", s.model)
	}
	if s.Locked {
		args = append(args, "--no-session-persistence")
	} else if s.sessionID != "" {
		args = append(args, "--resume", s.sessionID)
	}
	return args
}

// unavailableHints son textos de Claude Code que significan que no se puede
// usar ahora y conviene pasar al modelo local.
var unavailableHints = []string{"not logged in", "please run /login", "/login", "usage limit", "limit reached", "rate limit", "credit balance", "invalid api key", "connection error", "unable to connect", "network"}

func isUnavailableText(s string) bool {
	s = strings.ToLower(s)
	for _, h := range unavailableHints {
		if strings.Contains(s, h) {
			return true
		}
	}
	return false
}

func (s *ClaudeCodeSession) Send(ctx context.Context, text string) (string, error) {
	path, err := exec.LookPath(s.bin)
	if err != nil {
		return "", i18n.Errorf("%w: Claude Code no está instalado", ErrUnavailable)
	}
	cmd := exec.CommandContext(ctx, path, s.args(text)...)
	if home, err := os.UserHomeDir(); err == nil {
		cmd.Dir = home
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	if err := cmd.Start(); err != nil {
		return "", err
	}

	var result struct {
		Subtype   string `json:"subtype"`
		IsError   bool   `json:"is_error"`
		Result    string `json:"result"`
		SessionID string `json:"session_id"`
	}
	gotResult := false
	sc := bufio.NewScanner(stdout)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	for sc.Scan() {
		var ev struct {
			Type      string `json:"type"`
			SessionID string `json:"session_id"`
			Message   struct {
				Content []struct {
					Type  string          `json:"type"`
					Name  string          `json:"name"`
					Input json.RawMessage `json:"input"`
				} `json:"content"`
			} `json:"message"`
		}
		line := sc.Bytes()
		if json.Unmarshal(line, &ev) != nil {
			continue
		}
		if ev.SessionID != "" && !s.Locked {
			s.sessionID = ev.SessionID
		}
		switch ev.Type {
		case "assistant":
			for _, c := range ev.Message.Content {
				if c.Type == "tool_use" && s.OnTool != nil {
					s.OnTool(toolName(c.Name), c.Input)
				}
			}
		case "result":
			if json.Unmarshal(line, &result) == nil {
				gotResult = true
			}
		}
	}
	waitErr := cmd.Wait()

	if !gotResult {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" && waitErr != nil {
			msg = waitErr.Error()
		}
		if isUnavailableText(msg) {
			return "", fmt.Errorf("%w: %s", ErrUnavailable, msg)
		}
		return "", i18n.Errorf("Claude Code falló: %s", msg)
	}
	if result.SessionID != "" && !s.Locked {
		s.sessionID = result.SessionID
	}
	if result.IsError {
		if isUnavailableText(result.Result) {
			return "", fmt.Errorf("%w: %s", ErrUnavailable, result.Result)
		}
		return "", fmt.Errorf("Claude Code: %s", result.Result)
	}
	return strings.TrimSpace(result.Result), nil
}

// toolName saca el prefijo de MCP: las de cactus quedan con su nombre y las
// de Engram (mcp__engram__mem_save) como memory:mem_save.
func toolName(name string) string {
	if n, ok := strings.CutPrefix(name, "mcp__cactus__"); ok {
		return n
	}
	if n, ok := strings.CutPrefix(name, "mcp__engram__"); ok {
		return "memory:" + n
	}
	return name
}

// MemoryPrompt se suma al prompt de Tuna cuando tiene la memoria de Engram.
const MemoryPrompt = `
Memoria: tenés herramientas mem_* (Engram), la misma memoria que usan los agentes de código de esta compu. Si el pedido puede depender de algo anterior (una preferencia, algo que el usuario te contó o que ya se arregló), buscá primero con mem_search. Guardá con mem_save solo lo que va a servir de nuevo: preferencias del usuario, decisiones y la causa de problemas que costaron resolver, con scope "personal". Nunca guardes contraseñas, tokens ni datos privados. No menciones la memoria salvo que te pregunten.
`
