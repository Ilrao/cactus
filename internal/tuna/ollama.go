package tuna

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// DefaultOllamaModel es el modelo local por defecto: tiene que soportar
// herramientas (tool calling).
const DefaultOllamaModel = "qwen3:8b"

// DefaultOllamaURL es donde escucha Ollama.
const DefaultOllamaURL = "http://127.0.0.1:11434"

type ollamaToolCall struct {
	Function struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	} `json:"function"`
}

type ollamaMessage struct {
	Role      string           `json:"role"`
	Content   string           `json:"content"`
	ToolCalls []ollamaToolCall `json:"tool_calls,omitempty"`
	ToolName  string           `json:"tool_name,omitempty"`
}

// OllamaSession conversa con un modelo local por la API de Ollama.
type OllamaSession struct {
	agent    *Agent
	url      string
	model    string
	tools    []map[string]any
	messages []ollamaMessage
	http     *http.Client
}

func NewOllamaSession(agent *Agent, url, model string) *OllamaSession {
	if url == "" {
		url = DefaultOllamaURL
	}
	if model == "" {
		model = DefaultOllamaModel
	}
	s := &OllamaSession{
		agent: agent, url: strings.TrimRight(url, "/"), model: model,
		messages: []ollamaMessage{{Role: "system", Content: agent.System}},
		http:     &http.Client{Timeout: 5 * time.Minute},
	}
	for _, t := range agent.Tools {
		s.tools = append(s.tools, map[string]any{
			"type": "function",
			"function": map[string]any{
				"name":        t.Name,
				"description": t.Description,
				"parameters":  map[string]any{"type": "object", "properties": t.Properties, "required": t.Required},
			},
		})
	}
	return s
}

func (s *OllamaSession) Provider() string { return "Ollama (" + s.model + ")" }

func (s *OllamaSession) chat(ctx context.Context) (ollamaMessage, error) {
	body, err := json.Marshal(map[string]any{"model": s.model, "messages": s.messages, "tools": s.tools, "stream": false})
	if err != nil {
		return ollamaMessage{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.url+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return ollamaMessage{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.http.Do(req)
	if err != nil {
		return ollamaMessage{}, fmt.Errorf("no se pudo hablar con Ollama en %s (¿está corriendo? probá: pkexec systemctl start ollama): %w", s.url, err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return ollamaMessage{}, fmt.Errorf("Ollama respondió %s: %s", resp.Status, strings.TrimSpace(string(data)))
	}
	var out struct {
		Message ollamaMessage `json:"message"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return ollamaMessage{}, fmt.Errorf("respuesta de Ollama inesperada: %w", err)
	}
	return out.Message, nil
}

func (s *OllamaSession) Send(ctx context.Context, text string) (string, error) {
	s.messages = append(s.messages, ollamaMessage{Role: "user", Content: text})
	for range s.agent.maxSteps() {
		msg, err := s.chat(ctx)
		if err != nil {
			return "", err
		}
		msg.Role = "assistant"
		s.messages = append(s.messages, msg)
		if len(msg.ToolCalls) == 0 {
			return stripThink(msg.Content), nil
		}
		for _, tc := range msg.ToolCalls {
			out, isErr := s.agent.run(ctx, tc.Function.Name, tc.Function.Arguments)
			if isErr {
				out = "Error: " + out
			}
			s.messages = append(s.messages, ollamaMessage{Role: "tool", Content: out, ToolName: tc.Function.Name})
		}
	}
	return "", fmt.Errorf("Tuna hizo %d pasos sin terminar; cortó para no seguir dando vueltas", s.agent.maxSteps())
}

// stripThink saca el bloque <think>…</think> que algunos modelos locales
// escriben antes de la respuesta.
func stripThink(s string) string {
	if i := strings.Index(s, "</think>"); i >= 0 && strings.HasPrefix(strings.TrimSpace(s), "<think>") {
		s = s[i+len("</think>"):]
	}
	return strings.TrimSpace(s)
}
