package tuna

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// DefaultClaudeModel es el modelo de Claude por defecto.
const DefaultClaudeModel = "claude-opus-5-5"

// ClaudeSession conversa con Claude por la API de mensajes.
//
// El historial solo crece (se agregan las respuestas tal cual con ToParam),
// que es lo que necesitan los bloques de razonamiento de los modelos
// actuales para seguir siendo válidos en los turnos siguientes.
type ClaudeSession struct {
	agent    *Agent
	client   anthropic.Client
	model    string
	effort   anthropic.BetaOutputConfigEffort
	tools    []anthropic.BetaToolUnionParam
	messages []anthropic.BetaMessageParam
}

// NewClaudeSession crea una sesión. El cliente toma las credenciales de
// ANTHROPIC_API_KEY o del perfil de `ant auth login`.
// opts permite cambiar el cliente (por ejemplo, la URL en los tests).
func NewClaudeSession(agent *Agent, model, effort string, opts ...option.RequestOption) *ClaudeSession {
	if model == "" {
		model = DefaultClaudeModel
	}
	s := &ClaudeSession{agent: agent, client: anthropic.NewClient(opts...), model: model, effort: effortParam(effort)}
	for _, t := range agent.Tools {
		tp := anthropic.BetaToolParam{
			Name:        t.Name,
			Description: anthropic.String(t.Description),
			InputSchema: anthropic.BetaToolInputSchemaParam{Properties: t.Properties, Required: t.Required},
		}
		s.tools = append(s.tools, anthropic.BetaToolUnionParam{OfTool: &tp})
	}
	return s
}

func (s *ClaudeSession) Provider() string { return "Claude (" + s.model + ")" }

// ErrRefused indica que el modelo no quiso responder el pedido.
var ErrRefused = errors.New("Tuna no puede ayudar con ese pedido")

func (s *ClaudeSession) Send(ctx context.Context, text string) (string, error) {
	s.messages = append(s.messages, anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(text)))
	var reply []string
	for range s.agent.maxSteps() {
		resp, err := s.client.Beta.Messages.New(ctx, anthropic.BetaMessageNewParams{
			Model:     anthropic.Model(s.model),
			MaxTokens: 16000,
			System:    []anthropic.BetaTextBlockParam{{Text: s.agent.System}},
			Tools:     s.tools,
			Messages:  s.messages,
			// Por defecto "low": los pedidos de escritorio necesitan respuestas
			// rápidas. Se cambia con effort en tuna.toml.
			OutputConfig: anthropic.BetaOutputConfigParam{Effort: s.effort},
			// Si el modelo rechaza un pedido por sus políticas, el servidor
			// reintenta con otro modelo adecuado dentro de la misma llamada.
			Fallbacks: anthropic.BetaFallbacksParamOfDefault(),
			Betas:     []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01},
		})
		if err != nil {
			return "", err
		}
		// La respuesta entra al historial antes de ejecutar herramientas.
		s.messages = append(s.messages, resp.ToParam())

		if resp.StopReason == anthropic.BetaStopReasonRefusal {
			return "", ErrRefused
		}
		var results []anthropic.BetaContentBlockParamUnion
		for _, block := range resp.Content {
			switch b := block.AsAny().(type) {
			case anthropic.BetaTextBlock:
				if t := strings.TrimSpace(b.Text); t != "" {
					reply = append(reply, t)
				}
			case anthropic.BetaToolUseBlock:
				out, isErr := s.agent.run(ctx, b.Name, []byte(b.JSON.Input.Raw()))
				results = append(results, anthropic.NewBetaToolResultBlock(b.ID, out, isErr))
			}
		}
		if resp.StopReason != anthropic.BetaStopReasonToolUse {
			if resp.StopReason == anthropic.BetaStopReasonMaxTokens {
				reply = append(reply, "(La respuesta quedó cortada.)")
			}
			return strings.Join(reply, "\n"), nil
		}
		// Todos los resultados van juntos en un solo turno.
		s.messages = append(s.messages, anthropic.NewBetaUserMessage(results...))
	}
	return strings.Join(reply, "\n"), fmt.Errorf("Tuna hizo %d pasos sin terminar; cortó para no seguir dando vueltas", s.agent.maxSteps())
}
