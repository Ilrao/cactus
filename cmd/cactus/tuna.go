package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/oarpy/cactus/internal/agents"
	"github.com/oarpy/cactus/internal/distro"
	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/plan"
	"github.com/oarpy/cactus/internal/setup"
	"github.com/oarpy/cactus/internal/snapshot"
	"github.com/oarpy/cactus/internal/tuna"
	"github.com/oarpy/cactus/internal/voice"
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

	if len(args) >= 1 && args[0] == "undo" {
		return undoTuna(ctx, home)
	}

	// La shell muestra en el notch lo que hace Tuna (TunaState en QML).
	notify := tuna.NewShell()
	dim := func(s string) string { return "\x1b[2m" + s + "\x1b[0m" }
	showTool := func(desc string) { fmt.Fprintln(os.Stderr, dim("  › "+desc)) }
	onTool := func(name string, input json.RawMessage) {
		desc := describeTool(name, input)
		showTool(desc)
		notify.Tool(desc)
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
			if cfg.Memory {
				s.Memory, _ = exec.LookPath(agents.EngramBin)
			}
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
		// El atajo corre esto sin terminal: si ya está escuchando (se
		// apretó dos veces), la segunda no abre otra escucha.
		unlock, ok := tryLock(voiceLockPath())
		if !ok {
			return nil
		}
		defer unlock()
		return voiceTurn(ctx, home, voiceCfg, sessionFor(), notify)
	}
	if len(args) == 1 && args[0] == "listen" {
		return listenForWake(ctx, home, voiceCfg, newSession, notify)
	}
	if len(args) == 2 && args[0] == "wake" && (args[1] == "on" || args[1] == "off") {
		env := setup.SystemEnv(home)
		msg, err := setup.EnableWake(ctx, env, args[1] == "on")
		if err != nil {
			return err
		}
		fmt.Println(i18n.T(msg))
		return nil
	}

	// send atiende un pedido escrito y le cuenta a la shell cómo va.
	send := func(text string) (string, int, error) {
		turn := tuna.BeginTurn(home)
		notify.Heard(text)
		notify.Thinking()
		reply, err := sessionFor().Send(ctx, text)
		if err != nil {
			notify.Error(explainTunaError(err))
			return "", 0, err
		}
		undo := len(tuna.TurnUndo(home, turn))
		notify.Answer(reply, undo)
		return reply, undo, nil
	}
	ask := func(text string) {
		reply, _, err := send(text)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Tuna:", explainTunaError(err))
			return
		}
		fmt.Println(reply)
	}

	// ask --json: lo usa el launcher para mostrar la respuesta adentro.
	// Una línea JSON por evento: tool, answer (con undo) o error.
	if len(args) >= 2 && args[0] == "ask" && args[1] == "--json" {
		enc := json.NewEncoder(os.Stdout)
		showTool = func(desc string) { enc.Encode(tunaEvent{Event: "tool", Text: desc}) }
		reply, undo, err := send(strings.Join(args[2:], " "))
		if err != nil {
			enc.Encode(tunaEvent{Event: "error", Text: explainTunaError(err)})
			return nil
		}
		enc.Encode(tunaEvent{Event: "answer", Text: reply, Undo: undo})
		return nil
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

	fmt.Println(i18n.T("Tuna te escucha. Escribí tu pedido; para salir, Ctrl+D."))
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
		fmt.Println(i18n.Tf("Tuna usa Claude (provider = %q en tuna.toml): no hace falta cargar el modelo local", cfg.Provider))
		return nil
	}
	if !cfg.OllamaPreload {
		fmt.Println(i18n.T("La carga al iniciar está apagada (ollama_preload = false en tuna.toml)"))
		return nil
	}
	if err := tuna.WarmOllama(ctx, cfg, 2*time.Minute); err != nil {
		return i18n.Errorf("no se pudo cargar %s: %w", cfg.OllamaModel, err)
	}
	fmt.Println(i18n.Tf("%s quedó cargado en la GPU", cfg.OllamaModel))
	return nil
}

// tunaEvent es una línea de `cactus tuna ask --json`.
type tunaEvent struct {
	Event string `json:"event"`
	Text  string `json:"text,omitempty"`
	Undo  int    `json:"undo,omitempty"`
}

// undoTuna deshace los cambios como root del último pedido de Tuna que hizo
// alguno (vuelve al snapshot de antes de cada uno), con una sola contraseña.
func undoTuna(ctx context.Context, home string) error {
	list := tuna.LastUndo(home)
	if len(list) == 0 {
		fmt.Println(i18n.T("No hay nada de Tuna para deshacer."))
		return nil
	}
	pres := make([]int, len(list))
	for i, e := range list {
		pres[i] = e.Pre
		fmt.Println(i18n.Tf("Deshaciendo: %s", e.Command))
	}
	if err := snapshot.UndoMany(ctx, pres); err != nil {
		return i18n.Errorf("no se pudo deshacer: %w", err)
	}
	if err := tuna.DropUndo(home, list[0].Turn); err != nil {
		return err
	}
	fmt.Println(i18n.T("Listo: el sistema volvió a como estaba antes de ese pedido."))
	return nil
}

// voiceTurn escucha un pedido, se lo pasa a Tuna y lee la respuesta. La
// shell lo muestra en el notch.
func voiceTurn(ctx context.Context, home string, cfg voice.Config, session tuna.Session, notify *tuna.Shell) error {
	fmt.Println(i18n.T("Escuchando… hablá cuando quieras."))
	notify.Listening()
	pcm, err := voice.RecordLevels(ctx, notify.Level)
	if errors.Is(err, voice.ErrNoSpeech) {
		notify.Idle()
		fmt.Println(i18n.T("No escuché nada."))
		return nil
	}
	if err != nil {
		notify.Error(err.Error())
		return err
	}
	fmt.Println("\x1b[2m" + i18n.T("Transcribiendo…") + "\x1b[0m")
	notify.Thinking()
	text, err := voice.Transcribe(ctx, cfg, pcm)
	if err != nil {
		notify.Error(err.Error())
		return err
	}
	if text == "" {
		notify.Idle()
		fmt.Println(i18n.T("No te entendí."))
		return nil
	}
	fmt.Println("› " + text)
	reply := answerAloud(ctx, home, cfg, session, notify, text)
	fmt.Println(reply)
	return nil
}

// answerAloud le pasa el pedido a Tuna, lee la respuesta en voz alta y la
// deja en el notch (con Deshacer si cambió algo como root).
func answerAloud(ctx context.Context, home string, cfg voice.Config, session tuna.Session, notify *tuna.Shell, text string) string {
	turn := tuna.BeginTurn(home)
	notify.Heard(text)
	notify.Thinking()
	reply, err := session.Send(ctx, text)
	if err != nil {
		msg := explainTunaError(err)
		fmt.Fprintln(os.Stderr, "Tuna:", msg)
		notify.Error(msg)
		_ = voice.Speak(ctx, cfg, i18n.Tf("Uy, no pude: %s", msg))
		return ""
	}
	notify.Speaking(reply)
	if err := voice.Speak(ctx, cfg, reply); err != nil {
		fmt.Fprintln(os.Stderr, "\x1b[2m  › "+i18n.Tf("no pude hablar: %v", err)+"\x1b[0m")
	}
	notify.Answer(reply, len(tuna.TurnUndo(home, turn)))
	return reply
}

// listenForWake es el servicio que escucha "Tuna". Cada pedido sigue la
// conversación anterior, salvo que hayan pasado más de 10 minutos.
func listenForWake(ctx context.Context, home string, cfg voice.Config, newSession func(locked bool) tuna.Session, notify *tuna.Shell) error {
	var session tuna.Session
	var last time.Time
	l := voice.NewListener(cfg)
	l.Locked = tuna.ScreenLocked
	l.Record = func(ctx context.Context) ([]byte, error) { return voice.RecordLevels(ctx, notify.Level) }
	l.OnListen = notify.Listening
	l.OnIdle = notify.Idle
	l.OnHeard = func(text string) { fmt.Println(i18n.Tf("Pedido: %s", text)) }
	// La respuesta queda en el notch después de leerla (salvo con la
	// pantalla bloqueada: ahí no se muestra nada).
	var reply string
	var undo int
	speak := l.Speak
	l.Speak = func(ctx context.Context, text string) error {
		notify.Speaking(text)
		err := speak(ctx, text)
		if text != "" && text == reply {
			notify.Answer(reply, undo)
		} else {
			notify.Idle()
		}
		return err
	}
	l.Handle = func(ctx context.Context, command string, locked bool) string {
		reply, undo = "", 0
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
			notify.Heard(command)
		}
		turn := tuna.BeginTurn(home)
		notify.Thinking()
		text, err := s.Send(ctx, command)
		if err != nil {
			msg := explainTunaError(err)
			fmt.Println(i18n.Tf("Error: %s", msg))
			notify.Error(msg)
			return i18n.Tf("Uy, no pude: %s", msg)
		}
		fmt.Println("Tuna:", text)
		if !locked {
			reply, undo = text, len(tuna.TurnUndo(home, turn))
		}
		return text
	}
	fmt.Println(i18n.T("Tuna escucha su nombre."))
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
		why := strings.TrimPrefix(err.Error(), tuna.ErrUnavailable.Error()+": ")
		fmt.Fprintln(os.Stderr, "\x1b[2m  › "+i18n.Tf("Claude no está disponible (%s); sigo con %s", why, a.primary.Provider())+"\x1b[0m")
		return a.primary.Send(ctx, text)
	}
	return reply, err
}

func explainTunaError(err error) string {
	msg := err.Error()
	if errors.Is(err, tuna.ErrUnavailable) {
		low := strings.ToLower(msg)
		switch {
		// tuna arma ese error con el texto traducido: se compara con el mismo.
		case strings.Contains(low, "no está instalado") ||
			msg == i18n.Errorf("%w: Claude Code no está instalado", tuna.ErrUnavailable).Error():
			return i18n.T("Claude Code no está instalado. Corré cactus setup para instalarlo.")
		case strings.Contains(low, "login"):
			return i18n.T("falta iniciar sesión en Claude Code. Abrí una terminal, ejecutá claude y entrá con tu cuenta.")
		}
	}
	if strings.Contains(msg, "model") && strings.Contains(msg, "not found") {
		return msg + "\n" + i18n.Tf("Descargá el modelo con: ollama pull %s", tuna.DefaultOllamaModel)
	}
	return msg
}

// describeTool muestra en una línea qué está haciendo Tuna.
func describeTool(name string, input json.RawMessage) string {
	var p map[string]any
	_ = json.Unmarshal(input, &p)
	if tool, ok := strings.CutPrefix(name, "memory:"); ok {
		if strings.Contains(tool, "save") || strings.Contains(tool, "update") {
			return i18n.T("guardando en la memoria")
		}
		return i18n.T("buscando en la memoria")
	}
	switch name {
	case "open_app":
		return i18n.Tf("abriendo %v", p["name"])
	case "run_command":
		if b, _ := p["as_root"].(bool); b {
			return i18n.Tf("ejecutando: %v (como root, con pkexec)", p["command"])
		}
		return i18n.Tf("ejecutando: %v", p["command"])
	}
	return name
}
