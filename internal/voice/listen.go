package voice

import (
	"context"
	"errors"
	"io"

	"github.com/oarpy/cactus/internal/i18n"
)

// Listener escucha todo el tiempo y despierta a Tuna cuando alguien dice
// "Tuna". Las funciones se pueden reemplazar en los tests.
type Listener struct {
	Cfg Config

	Microphone func(ctx context.Context) (io.ReadCloser, error)
	Transcribe func(ctx context.Context, model, prompt string, pcm []byte) (string, error)
	Record     func(ctx context.Context) ([]byte, error)
	Play       func(ctx context.Context, wav []byte) error
	Speak      func(ctx context.Context, text string) error
	// Locked dice si la pantalla está bloqueada; se le pasa a Handle para
	// que Tuna solo responda preguntas.
	Locked func() bool
	// Handle ejecuta un pedido y devuelve la respuesta para leerla.
	Handle func(ctx context.Context, command string, locked bool) string
	// OnHeard muestra lo que se transcribió (para el registro del servicio).
	OnHeard func(text string)
	// OnListen avisa que, después del pitido, se está escuchando el pedido.
	OnListen func()
	// OnIdle avisa que terminó sin pedido (no se escuchó o no se entendió).
	OnIdle func()
}

// NewListener arma un Listener con el micrófono, whisper y Piper reales.
func NewListener(cfg Config) *Listener {
	return &Listener{
		Cfg:        cfg,
		Microphone: Microphone,
		Transcribe: func(ctx context.Context, model, prompt string, pcm []byte) (string, error) {
			return TranscribeWith(ctx, cfg, model, prompt, pcm)
		},
		Record: Record,
		Play:   PlayWAV,
		Speak:  func(ctx context.Context, text string) error { return Speak(ctx, cfg, text) },
	}
}

// Run escucha hasta que se cancela el contexto o se corta el micrófono.
func (l *Listener) Run(ctx context.Context) error {
	for {
		heard, err := l.waitForWake(ctx)
		if err != nil || ctx.Err() != nil {
			if errors.Is(err, io.EOF) || ctx.Err() != nil {
				return nil
			}
			return err
		}
		l.respond(ctx, heard)
	}
}

type wake struct {
	pcm     []byte // la frase que tenía "Tuna"
	command string // el pedido según el modelo rápido ("" si solo dijo "Tuna")
}

// waitForWake abre el micrófono y devuelve la primera frase que empieza
// con "Tuna". El micrófono se cierra mientras Tuna atiende el pedido, así
// no se escucha a sí misma.
func (l *Listener) waitForWake(ctx context.Context) (wake, error) {
	mic, err := l.Microphone(ctx)
	if err != nil {
		return wake{}, err
	}
	defer mic.Close()
	seg := NewSegmenter()
	frame := make([]byte, frameLen*2)
	for {
		if _, err := io.ReadFull(mic, frame); err != nil {
			return wake{}, io.EOF
		}
		u := seg.Feed(frame)
		if u == nil {
			continue
		}
		text, err := l.Transcribe(ctx, l.Cfg.WakeModel, "Tuna", u)
		if err != nil {
			return wake{}, err
		}
		if cmd, ok := MatchWake(text); ok {
			return wake{pcm: u, command: cmd}, nil
		}
	}
}

func (l *Listener) idle() {
	if l.OnIdle != nil {
		l.OnIdle()
	}
}

func (l *Listener) heard(s string) {
	if l.OnHeard != nil {
		l.OnHeard(s)
	}
}

func (l *Listener) respond(ctx context.Context, w wake) {
	locked := l.Locked != nil && l.Locked()
	command := w.command
	if command == "" {
		// Solo la llamaron: pitido y se escucha el pedido.
		_ = l.Play(ctx, Beep())
		if l.OnListen != nil {
			l.OnListen()
		}
		pcm, err := l.Record(ctx)
		if err != nil {
			l.idle()
			if errors.Is(err, ErrNoSpeech) {
				return
			}
			_ = l.Speak(ctx, i18n.T("No pude escucharte."))
			return
		}
		command, err = l.Transcribe(ctx, l.Cfg.WhisperModel, "", pcm)
		if err != nil || command == "" {
			l.idle()
			_ = l.Speak(ctx, i18n.T("No te entendí."))
			return
		}
	} else if text, err := l.Transcribe(ctx, l.Cfg.WhisperModel, "Tuna", w.pcm); err == nil {
		// El pedido vino junto con la palabra: se transcribe de nuevo con
		// el modelo más preciso.
		if cmd, ok := MatchWake(text); ok && cmd != "" {
			command = cmd
		}
	}
	l.heard(command)
	if reply := l.Handle(ctx, command, locked); reply != "" {
		_ = l.Speak(ctx, reply)
	}
}
