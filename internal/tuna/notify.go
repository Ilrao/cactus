package tuna

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Shell le cuenta a cactushell qué está haciendo Tuna, para el notch:
// escuchando (con el nivel del micrófono), pensando, qué herramienta usa,
// hablando y la respuesta (`qs -c cactus ipc call tuna …`, TunaState en
// QML). Si la shell no está corriendo no pasa nada: se deja de intentar
// por medio minuto.
type Shell struct {
	// Call manda una llamada; se reemplaza en las pruebas.
	Call func(ctx context.Context, args ...string) error

	mu        sync.Mutex
	offUntil  time.Time
	levelBusy atomic.Bool
	lastLevel atomic.Int64
}

// NewShell arma el aviso a la shell real (nil si no está quickshell).
func NewShell() *Shell {
	if _, err := exec.LookPath("qs"); err != nil {
		return nil
	}
	return &Shell{Call: func(ctx context.Context, args ...string) error {
		ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		return exec.CommandContext(ctx, "qs", append([]string{"-c", "cactus", "ipc", "call", "tuna"}, args...)...).Run()
	}}
}

// arg prepara un texto para pasarlo como argumento: una sola línea, sin
// guion al principio (se tomaría como opción) y no muy largo.
func arg(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > max {
		s = string(r[:max-1]) + "…"
	}
	if strings.HasPrefix(s, "-") {
		s = "–" + s[1:]
	}
	return s
}

func (s *Shell) send(args ...string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if time.Now().Before(s.offUntil) {
		return
	}
	if err := s.Call(context.Background(), args...); err != nil {
		s.offUntil = time.Now().Add(30 * time.Second)
	}
}

// Listening: empezó a grabar el pedido.
func (s *Shell) Listening() { s.send("listening") }

// Level manda el nivel del micrófono (0 a 1). Va aparte y se saltea si la
// anterior todavía no llegó, así no frena la grabación.
func (s *Shell) Level(v float64) {
	if s == nil {
		return
	}
	now := time.Now().UnixMilli()
	if now-s.lastLevel.Load() < 120 || !s.levelBusy.CompareAndSwap(false, true) {
		return
	}
	s.lastLevel.Store(now)
	go func() {
		defer s.levelBusy.Store(false)
		s.mu.Lock()
		off := time.Now().Before(s.offUntil)
		s.mu.Unlock()
		if !off {
			_ = s.Call(context.Background(), "level", strconv.FormatFloat(min(1, max(0, v)), 'f', 2, 64))
		}
	}()
}

// Heard: lo que se entendió del pedido.
func (s *Shell) Heard(text string) { s.send("heard", arg(text, 200)) }

// Thinking: Tuna está pensando la respuesta.
func (s *Shell) Thinking() { s.send("thinking") }

// Tool: qué está haciendo (una línea, como en la terminal).
func (s *Shell) Tool(text string) { s.send("tool", arg(text, 120)) }

// Speaking: está leyendo la respuesta en voz alta.
func (s *Shell) Speaking(text string) { s.send("speaking", arg(text, 600)) }

// Answer: la respuesta, y cuántos cambios se pueden deshacer.
func (s *Shell) Answer(text string, undo int) { s.send("answer", arg(text, 600), strconv.Itoa(undo)) }

// Error: no pudo.
func (s *Shell) Error(text string) { s.send("fail", arg(text, 300)) }

// Idle: terminó sin nada que mostrar.
func (s *Shell) Idle() { s.send("idle") }
