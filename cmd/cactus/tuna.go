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
	"time"

	"github.com/Oarrrr/cactus/internal/distro"
	"github.com/Oarrrr/cactus/internal/plan"
	"github.com/Oarrrr/cactus/internal/setup"
	"github.com/Oarrrr/cactus/internal/tuna"
	"github.com/Oarrrr/cactus/internal/voice"
)

// newTunaAgent arma a Tuna con el prompt y las herramientas del sistema.
// locked es el modo de pantalla bloqueada: solo preguntas.
func newTunaAgent(home string, locked bool) *tuna.Agent {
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
	logPath := filepath.Join(home, ".local", "state", "cactus", "tuna.log")
	if locked {
		return &tuna.Agent{
			System:  tuna.LockedPrompt(),
			Tools:   tuna.LockedTools(tuna.SystemEnv(home)),
			LogPath: logPath,
			Locked:  tuna.ScreenLocked,
		}
	}
	info, _ := distro.Detect()
	return &tuna.Agent{
		System: tuna.SystemPrompt(tuna.Context{
			Distro: info.Name, Terminal: first("terminal"), Browser: first("browser"),
			Files: first("files"), Style: first("style"),
		}),
		Tools:   tuna.Tools(tuna.SystemEnv(home)),
		LogPath: logPath,
		Locked:  tuna.ScreenLocked,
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
	if len(args) >= 1 && args[0] == "mcp" {
		locked := len(args) == 2 && args[1] == "--locked"
		return newTunaAgent(home, locked).ServeMCP(ctx, os.Stdin, os.Stdout)
	}
	if len(args) >= 2 && args[0] == "voice" {
		return runTunaVoice(ctx, home, args[1:])
	}
	cfg := tuna.LoadConfig(tunaConfigPath())
	voiceCfg := cfg.VoiceConfig(home)
	if len(args) > 0 && args[0] == "say" {
		return voice.Speak(ctx, voiceCfg, strings.Join(args[1:], " "))
	}

	dim := func(s string) string { return "\x1b[2m" + s + "\x1b[0m" }
	onTool := func(name string, input json.RawMessage) {
		fmt.Fprintln(os.Stderr, dim("  › "+describeTool(name, input)))
	}
	if len(args) == 1 && args[0] == "warm" {
		return warmTuna(ctx, cfg)
	}
	cactus := setup.SystemEnv(home).CactusBin

	// newSession arma una sesión del proveedor configurado. Con la pantalla
	// bloqueada usa el agente de solo preguntas y no guarda nada.
	newSession := func(locked bool) tuna.Session {
		agent := newTunaAgent(home, locked)
		agent.OnTool = onTool
		claude := func() tuna.Session {
			s := tuna.NewClaudeCodeSession(agent, "claude", cactus, cfg.ClaudeModel)
			s.Locked = locked
			return s
		}
		local := func() tuna.Session { return tuna.NewOllamaSession(agent, cfg) }
		switch cfg.Provider {
		case "claude-code":
			return claude()
		case "ollama":
			return local()
		}
		return &autoSession{primary: claude(), fallback: local}
	}
	session := newSession(false)
	// sessionFor usa una sesión nueva y sin memoria cada vez que la
	// pantalla está bloqueada, para que nadie pueda preguntar por lo anterior.
	sessionFor := func() tuna.Session {
		if tuna.ScreenLocked() {
			return newSession(true)
		}
		return session
	}

	if len(args) == 1 && args[0] == "voice" {
		return voiceTurn(ctx, voiceCfg, sessionFor())
	}
	if len(args) == 1 && args[0] == "listen" {
		return listenForWake(ctx, voiceCfg, newSession)
	}
	if len(args) == 2 && args[0] == "wake" && (args[1] == "on" || args[1] == "off") {
		env := setup.SystemEnv(home)
		msg, err := setup.EnableWake(ctx, env, args[1] == "on")
		if err != nil {
			return err
		}
		fmt.Println(msg)
		return nil
	}

	ask := func(text string) {
		reply, err := sessionFor().Send(ctx, text)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Tuna:", explainTunaError(err))
			return
		}
		fmt.Println(reply)
	}

	// chat: responde el pedido y sigue la conversación (lo usa el launcher).
	if len(args) > 0 && args[0] == "chat" {
		if len(args) > 1 {
			text := strings.Join(args[1:], " ")
			fmt.Println("› " + text)
			ask(text)
		}
		args = nil
	} else if len(args) > 0 {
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

// warmTuna carga el modelo local en la GPU (lo corre Niri al iniciar la
// sesión), así el primer pedido no espera a que se cargue. Con Claude como
// proveedor no hace nada: el modelo ocuparía la GPU sin usarse.
func warmTuna(ctx context.Context, cfg tuna.Config) error {
	if cfg.Provider != "ollama" {
		fmt.Println("Tuna usa Claude (provider = \"" + cfg.Provider + "\" en tuna.toml): no hace falta cargar el modelo local")
		return nil
	}
	if !cfg.OllamaPreload {
		fmt.Println("La carga al iniciar está apagada (ollama_preload = false en tuna.toml)")
		return nil
	}
	if err := tuna.WarmOllama(ctx, cfg, 2*time.Minute); err != nil {
		return fmt.Errorf("no se pudo cargar %s: %w", cfg.OllamaModel, err)
	}
	fmt.Println(cfg.OllamaModel + " quedó cargado en la GPU")
	return nil
}

// voiceTurn escucha un pedido, se lo pasa a Tuna y lee la respuesta.
func voiceTurn(ctx context.Context, cfg voice.Config, session tuna.Session) error {
	fmt.Println("Escuchando… hablá cuando quieras.")
	pcm, err := voice.Record(ctx)
	if errors.Is(err, voice.ErrNoSpeech) {
		fmt.Println("No escuché nada.")
		return nil
	}
	if err != nil {
		return err
	}
	fmt.Println("\x1b[2mTranscribiendo…\x1b[0m")
	text, err := voice.Transcribe(ctx, cfg, pcm)
	if err != nil {
		return err
	}
	if text == "" {
		fmt.Println("No te entendí.")
		return nil
	}
	fmt.Println("› " + text)
	reply, err := session.Send(ctx, text)
	if err != nil {
		msg := explainTunaError(err)
		fmt.Fprintln(os.Stderr, "Tuna:", msg)
		_ = voice.Speak(ctx, cfg, "Uy, no pude: "+msg)
		return nil
	}
	fmt.Println(reply)
	if err := voice.Speak(ctx, cfg, reply); err != nil {
		fmt.Fprintln(os.Stderr, "\x1b[2m  › no pude hablar: "+err.Error()+"\x1b[0m")
	}
	return nil
}

// listenForWake es el servicio que escucha "Tuna". Cada pedido sigue la
// conversación anterior, salvo que hayan pasado más de 10 minutos.
func listenForWake(ctx context.Context, cfg voice.Config, newSession func(locked bool) tuna.Session) error {
	var session tuna.Session
	var last time.Time
	l := voice.NewListener(cfg)
	l.Locked = tuna.ScreenLocked
	l.OnHeard = func(text string) { fmt.Println("Pedido:", text) }
	l.Handle = func(ctx context.Context, command string, locked bool) string {
		s := session
		if locked {
			// Bloqueada: sesión nueva, sin memoria y solo preguntas.
			s = newSession(true)
		} else {
			if session == nil || time.Since(last) > 10*time.Minute {
				session = newSession(false)
			}
			last = time.Now()
			s = session
		}
		reply, err := s.Send(ctx, command)
		if err != nil {
			msg := explainTunaError(err)
			fmt.Println("Error:", msg)
			return "Uy, no pude: " + msg
		}
		fmt.Println("Tuna:", reply)
		return reply
	}
	fmt.Println("Tuna escucha su nombre.")
	return l.Run(ctx)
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
