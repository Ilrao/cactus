package voice

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
)

type fakeListener struct {
	l          *Listener
	wakeTexts  []string // lo que "dice" el modelo rápido en cada frase
	cmdTexts   []string // lo que dice el modelo preciso
	handled    []string
	lockedReq  []bool
	spoken     []string
	beeps      int
	recordings int
}

func newFake(audio []byte, wakeTexts, cmdTexts []string) *fakeListener {
	f := &fakeListener{wakeTexts: wakeTexts, cmdTexts: cmdTexts}
	used := false
	f.l = &Listener{
		Cfg: Config{WhisperModel: "small", WakeModel: "base"},
		Microphone: func(context.Context) (io.ReadCloser, error) {
			if used {
				return io.NopCloser(bytes.NewReader(nil)), nil // se terminó el audio
			}
			used = true
			return io.NopCloser(bytes.NewReader(audio)), nil
		},
		Transcribe: func(_ context.Context, model, _ string, _ []byte) (string, error) {
			var list *[]string
			if model == "base" {
				list = &f.wakeTexts
			} else {
				list = &f.cmdTexts
			}
			if len(*list) == 0 {
				return "", nil
			}
			t := (*list)[0]
			*list = (*list)[1:]
			return t, nil
		},
		Record: func(context.Context) ([]byte, error) { f.recordings++; return tone(500, 6000), nil },
		Play:   func(context.Context, []byte) error { f.beeps++; return nil },
		Speak:  func(_ context.Context, s string) error { f.spoken = append(f.spoken, s); return nil },
		Handle: func(_ context.Context, c string, locked bool) string {
			f.handled = append(f.handled, c)
			f.lockedReq = append(f.lockedReq, locked)
			return "listo"
		},
	}
	return f
}

func phrases(n int) []byte {
	parts := [][]byte{tone(500, 0)}
	for i := 0; i < n; i++ {
		parts = append(parts, tone(1200, 6000), tone(1000, 0))
	}
	return bytes.Join(parts, nil)
}

func TestListenerIgnoresOtherSpeech(t *testing.T) {
	f := newFake(phrases(2), []string{"una cosa más", "la luna"}, nil)
	if err := f.l.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(f.handled) != 0 || f.beeps != 0 {
		t.Fatalf("no tenía que activarse: %v", f.handled)
	}
}

func TestListenerCommandInSamePhrase(t *testing.T) {
	f := newFake(phrases(1), []string{"Tuna, abrime android estudio"}, []string{"Tuna, abrime Android Studio."})
	f.l.Run(context.Background())
	if len(f.handled) != 1 || f.handled[0] != "abrime Android Studio." {
		t.Fatalf("pedido: %v (tiene que usar la transcripción precisa)", f.handled)
	}
	if f.beeps != 0 || f.recordings != 0 {
		t.Fatal("con el pedido incluido no hace falta pitido ni grabar de nuevo")
	}
	if len(f.spoken) != 1 || f.spoken[0] != "listo" {
		t.Fatalf("respuesta hablada: %v", f.spoken)
	}
}

func TestListenerWakeThenCommand(t *testing.T) {
	f := newFake(phrases(1), []string{"Tuna."}, []string{"poné música"})
	f.l.Run(context.Background())
	if f.beeps != 1 || f.recordings != 1 {
		t.Fatalf("pitido=%d grabaciones=%d", f.beeps, f.recordings)
	}
	if len(f.handled) != 1 || f.handled[0] != "poné música" {
		t.Fatalf("pedido: %v", f.handled)
	}
}

func TestListenerLockedScreen(t *testing.T) {
	f := newFake(phrases(1), []string{"Tuna, ¿cuánta batería queda?"}, []string{"Tuna, ¿cuánta batería queda?"})
	f.l.Locked = func() bool { return true }
	f.l.Run(context.Background())
	if len(f.handled) != 1 || !f.lockedReq[0] {
		t.Fatalf("con la pantalla bloqueada el pedido va en modo bloqueado: %v %v", f.handled, f.lockedReq)
	}
	if !strings.Contains(f.handled[0], "batería") {
		t.Fatalf("pedido: %v", f.handled)
	}
}
