package tuna

import (
	"os"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

// Config es ~/.config/cactus/tuna.toml.
type Config struct {
	Provider    string // claude | ollama | auto
	ClaudeModel string
	Effort      string // low | medium | high | xhigh | max
	OllamaModel string
	OllamaURL   string
}

// DefaultConfigFile es el contenido inicial de tuna.toml para un proveedor.
func DefaultConfigFile(provider string) string {
	return `# Configuración de Tuna. La crea cactus setup; podés cambiarla.

# claude: usa Claude. ollama: usa un modelo local.
# auto: usa Claude y, si no hay credenciales o conexión, el modelo local.
provider = "` + provider + `"

claude_model = "` + DefaultClaudeModel + `"
# Cuánto piensa Claude: low, medium, high, xhigh o max.
effort = "low"

ollama_model = "` + DefaultOllamaModel + `"
ollama_url = "` + DefaultOllamaURL + `"
`
}

// LoadConfig lee tuna.toml. Lo que falte toma el valor por defecto.
func LoadConfig(path string) Config {
	c := Config{Provider: "auto", ClaudeModel: DefaultClaudeModel, Effort: "low", OllamaModel: DefaultOllamaModel, OllamaURL: DefaultOllamaURL}
	b, err := os.ReadFile(path)
	if err != nil {
		return c
	}
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		k, v, ok := strings.Cut(l, "=")
		if !ok {
			continue
		}
		v = strings.Trim(strings.TrimSpace(v), `"`)
		if v == "" {
			continue
		}
		switch strings.TrimSpace(k) {
		case "provider":
			c.Provider = v
		case "claude_model":
			c.ClaudeModel = v
		case "effort":
			c.Effort = v
		case "ollama_model":
			c.OllamaModel = v
		case "ollama_url":
			c.OllamaURL = v
		}
	}
	return c
}

func effortParam(e string) anthropic.BetaOutputConfigEffort {
	switch e {
	case "medium":
		return anthropic.BetaOutputConfigEffortMedium
	case "high":
		return anthropic.BetaOutputConfigEffortHigh
	case "xhigh":
		return anthropic.BetaOutputConfigEffortXhigh
	case "max":
		return anthropic.BetaOutputConfigEffortMax
	}
	return anthropic.BetaOutputConfigEffortLow
}
