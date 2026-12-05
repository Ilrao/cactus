package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Ilrao/cactus/internal/distro"
	"github.com/Ilrao/cactus/internal/plan"
	"github.com/Ilrao/cactus/internal/setup"
	"github.com/Ilrao/cactus/internal/tuna"
)

// newTunaAgent arma a Tuna con el prompt y las herramientas del sistema.
func newTunaAgent(home string) *tuna.Agent {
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
	return &tuna.Agent{
		System: tuna.SystemPrompt(tuna.Context{
			Distro: info.Name, Terminal: first("terminal"), Browser: first("browser"),
			Files: first("files"), Style: first("style"),
		}),
		Tools:   tuna.Tools(tuna.SystemEnv(home)),
		LogPath: filepath.Join(home, ".local", "state", "cactus", "tuna.log"),
	}
}

// runTuna atiende `cactus tuna [pedido…]`. Con un pedido responde y sale;
// sin pedido abre una conversación. `cactus tuna mcp` es el servidor de
// herramientas que usa Claude Code.
func runTuna(ctx context.Context, args []string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	agent := newTunaAgent(home)
	if len(args) == 1 && args[0] == "mcp" {
		return agent.ServeMCP(ctx, os.Stdin, os.Stdout)
	}

	dim := func(s string) string { return "\x1b[2m" + s + "\x1b[0m" }
	agent.OnTool = func(name string, input json.RawMessage) {
		fmt.Fprintln(os.Stderr, dim("  › "+describeTool(name, input)))
	}
	cfg := tuna.LoadConfig(filepath.Join(configDir(), "cactus", "tuna.toml"))
	claude := func() tuna.Session {
		return tuna.NewClaudeCodeSession(agent, "claude", setup.SystemEnv(home).CactusBin, cfg.ClaudeModel)
	}
	local := func() tuna.Session { return tuna.NewOllamaSession(agent, cfg.OllamaURL, cfg.OllamaModel) }

	var session tuna.Session
	switch cfg.Provider {
	case "claude-code":
		session = claude()
	case "ollama":
		session = local()
	default:
		session = &autoSession{primary: claude(), fallback: local}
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

// autoSession usa Claude Code y, si no está disponible, pasa al modelo
// local por el resto de la conversación.
type autoSession struct {
	primary  tuna.Session
	fallback func() tuna.Session
	switched bool
}

func (a *autoSession) Provider() string { return a.primary.Provider() }

func (a *autoSession) Send(ctx context.Context, text string) (string, error) {
	reply, err := a.primary.Send(ctx, text)
	if err != nil && !a.switched && errors.Is(err, tuna.ErrUnavailable) {
		a.switched = true
		a.primary = a.fallback()
		fmt.Fprintln(os.Stderr, "\x1b[2m  › Claude no está disponible ("+strings.TrimPrefix(err.Error(), tuna.ErrUnavailable.Error()+": ")+"); sigo con "+a.primary.Provider()+"\x1b[0m")
		return a.primary.Send(ctx, text)
	}
	return reply, err
}

func explainTunaError(err error) string {
	msg := err.Error()
	if errors.Is(err, tuna.ErrUnavailable) {
		low := strings.ToLower(msg)
		switch {
		case strings.Contains(low, "no está instalado"):
			return "Claude Code no está instalado. Corré cactus setup para instalarlo."
		case strings.Contains(low, "login"):
			return "falta iniciar sesión en Claude Code. Abrí una terminal, ejecutá claude y entrá con tu cuenta."
		}
	}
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
