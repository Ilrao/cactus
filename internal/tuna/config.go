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
	// OllamaKeepAlive es cuánto queda el modelo cargado en la GPU después de
	// responder: "-1" para siempre, "0" lo saca enseguida, o una duración
	// ("30m", "2h") o una cantidad de segundos.
	OllamaKeepAlive string
	// OllamaThink deja que los modelos que "piensan" (qwen3, deepseek-r1…)
	// razonen antes de responder: contestan mejor pero tardan mucho más.
	OllamaThink bool
	// OllamaPreload carga el modelo en la GPU al iniciar la sesión (cactus
	// tuna warm), para que el primer pedido no tenga que esperarlo.
	OllamaPreload bool
}

// DefaultOllamaKeepAlive deja el modelo cargado hasta que se reinicie Ollama.
const DefaultOllamaKeepAlive = "-1"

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

# Cuánto queda el modelo local cargado en la GPU después de responder, para
# no tener que cargarlo de nuevo en cada pedido. "-1": siempre (hasta que se
# reinicie Ollama); "0": se saca enseguida; o un tiempo como "30m" o "2h".
ollama_keep_alive = "` + DefaultOllamaKeepAlive + `"

# Cargar el modelo local en la GPU al iniciar la sesión, así el primer pedido
# no lo espera. Solo se usa con provider = "ollama" (con "auto" responde
# Claude y el modelo local ocuparía la memoria de la GPU sin usarse).
ollama_preload = true

# Dejar que el modelo local "piense" antes de responder (qwen3, deepseek-r1…):
# responde mejor los pedidos difíciles, pero tarda mucho más.
ollama_think = false
`
}

// LoadConfig lee tuna.toml. Lo que falte toma el valor por defecto.
func LoadConfig(path string) Config {
	c := Config{
		Provider: "auto", OllamaModel: DefaultOllamaModel, OllamaURL: DefaultOllamaURL,
		OllamaKeepAlive: DefaultOllamaKeepAlive, OllamaPreload: true,
	}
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
		case "ollama_keep_alive":
			c.OllamaKeepAlive = v
		case "ollama_think":
			c.OllamaThink = v == "true"
		case "ollama_preload":
			c.OllamaPreload = v != "false"
		}
	}
	return c
}
