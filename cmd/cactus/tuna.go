package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"

	"github.com/Ilrao/cactus/internal/distro"
	"github.com/Ilrao/cactus/internal/plan"
	"github.com/Ilrao/cactus/internal/tuna"
	"github.com/anthropics/anthropic-sdk-go/v2"
)

// runTuna atiende `cactus tuna [pedido…]`. Con un pedido responde y sale;
// sin pedido abre una conversación.
func runTuna(ctx context.Context, args []string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	cfg := tuna.LoadConfig(filepath.Join(configDir(), "cactus", "tuna.toml"))

	sel := plan.Selection{}
	if path, err := selectionPath(); err == nil {
		if s, err := plan.Load(path); err == nil {
			sel = s
		}
	}
	first := func(k string) string {
		if v := sel[k]; len(v) > 0 {
			return v[0]
		}
		return ""
	}
	info, _ := distro.Detect()

	dim := func(s string) string { return "\x1b[2m" + s + "\x1b[0m" }
	agent := &tuna.Agent{
		System: tuna.SystemPrompt(tuna.Context{
			Distro: info.Name, Terminal: first("terminal"), Browser: first("browser"),
			Files: first("files"), Style: first("style"),
		}),
		Tools:   tuna.Tools(tuna.SystemEnv(home)),
		LogPath: filepath.Join(home, ".local", "state", "cactus", "tuna.log"),
		OnTool: func(name string, input json.RawMessage) {
			fmt.Fprintln(os.Stderr, dim("  › "+describeTool(name, input)))
		},
	}

	var session tuna.Session
	switch cfg.Provider {
	case "claude":
		session = tuna.NewClaudeSession(agent, cfg.ClaudeModel, cfg.Effort)
	case "ollama":
		session = tuna.NewOllamaSession(agent, cfg.OllamaURL, cfg.OllamaModel)
	default:
		session = &autoSession{
			primary:  tuna.NewClaudeSession(agent, cfg.ClaudeModel, cfg.Effort),
			fallback: func() tuna.Session { return tuna.NewOllamaSession(agent, cfg.OllamaURL, cfg.OllamaModel) },
		}
	}

	ask := func(text string) {
		reply, err := session.Send(ctx, text)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Tuna:", explainTunaError(err))
			return
		}
		fmt.Println(reply)
	}

	if len(args) > 0 {
		ask(strings.Join(args, " "))
		return nil
	}

	fmt.Println("Tuna te escucha. Escribí tu pedido; para salir, Ctrl+D.")
	in := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("\n› ")
		if !in.Scan() {
			fmt.Println()
			return nil
		}
		if text := strings.TrimSpace(in.Text()); text != "" {
			ask(text)
		}
	}
}

// autoSession usa Claude y, si no hay credenciales o conexión, pasa al
// modelo local por el resto de la conversación.
type autoSession struct {
	primary  tuna.Session
	fallback func() tuna.Session
	switched bool
}

func (a *autoSession) Provider() string { return a.primary.Provider() }

func (a *autoSession) Send(ctx context.Context, text string) (string, error) {
	reply, err := a.primary.Send(ctx, text)
	if err != nil && !a.switched && claudeUnavailable(err) {
		a.switched = true
		a.primary = a.fallback()
		fmt.Fprintln(os.Stderr, "\x1b[2m  › Claude no está disponible; sigo con "+a.primary.Provider()+"\x1b[0m")
		return a.primary.Send(ctx, text)
	}
	return reply, err
}

// claudeUnavailable distingue "no hay credenciales o red" de otros errores.
func claudeUnavailable(err error) bool {
	var apiErr *anthropic.Error
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode == 401 || apiErr.StatusCode == 403
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "api key") || strings.Contains(msg, "credential") || strings.Contains(msg, "no such host")
}

func explainTunaError(err error) string {
	var apiErr *anthropic.Error
	if errors.As(err, &apiErr) {
		switch apiErr.StatusCode {
		case 401, 403:
			return "Claude no aceptó las credenciales. Iniciá sesión con: ant auth login (o definí ANTHROPIC_API_KEY)."
		case 429:
			return "Claude está limitando los pedidos. Probá de nuevo en un rato."
		case 529, 500, 502, 503:
			return "Claude no está respondiendo bien ahora. Probá de nuevo en un rato."
		}
	}
	if errors.Is(err, tuna.ErrRefused) {
		return "no puedo ayudarte con ese pedido."
	}
	msg := err.Error()
	if strings.Contains(msg, "model") && strings.Contains(msg, "not found") {
		return msg + "\nDescargá el modelo con: ollama pull " + tuna.DefaultOllamaModel
	}
	return msg
}

// describeTool muestra en una línea qué está haciendo Tuna.
func describeTool(name string, input json.RawMessage) string {
	var p map[string]any
	_ = json.Unmarshal(input, &p)
	switch name {
	case "open_app":
		return fmt.Sprintf("abriendo %v", p["name"])
	case "run_command":
		root := ""
		if b, _ := p["as_root"].(bool); b {
			root = " (como root, con pkexec)"
		}
		return fmt.Sprintf("ejecutando: %v%s", p["command"], root)
	}
	return name
}
