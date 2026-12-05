package tuna

import (
	"os"
	"strings"
)

// Config es ~/.config/cactus/tuna.toml.
type Config struct {
	Provider    string // claude-code | ollama | auto
	ClaudeModel string // "" = el modelo por defecto de la cuenta
	OllamaModel string
	OllamaURL   string
}

// DefaultConfigFile es el contenido inicial de tuna.toml para un proveedor.
func DefaultConfigFile(provider string) string {
	return `# Configuración de Tuna. La crea cactus setup; podés cambiarla.

# claude-code: usa Claude con tu suscripción, a través de Claude Code.
# ollama: usa un modelo local.
# auto: usa Claude Code y, si no está disponible (sin sesión, sin conexión o
#       sin límite del plan), el modelo local.
provider = "` + provider + `"

# Modelo de Claude Code (por ejemplo "sonnet" u "opus"). Vacío: el de tu cuenta.
claude_model = ""

ollama_model = "` + DefaultOllamaModel + `"
ollama_url = "` + DefaultOllamaURL + `"
`
}

// LoadConfig lee tuna.toml. Lo que falte toma el valor por defecto.
func LoadConfig(path string) Config {
	c := Config{Provider: "auto", OllamaModel: DefaultOllamaModel, OllamaURL: DefaultOllamaURL}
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
		case "ollama_model":
			c.OllamaModel = v
		case "ollama_url":
			c.OllamaURL = v
		}
	}
	return c
}
