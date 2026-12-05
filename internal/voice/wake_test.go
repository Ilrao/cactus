package voice

import (
	"bytes"
	"testing"
)

func feedAll(s *Segmenter, pcm []byte) [][]byte {
	var out [][]byte
	for i := 0; i+frameLen*2 <= len(pcm); i += frameLen * 2 {
		if u := s.Feed(pcm[i : i+frameLen*2]); u != nil {
			out = append(out, u)
		}
	}
	return out
}

func ms(b []byte) int { return len(b) / 2 * 1000 / SampleRate }

func TestSegmenterSplitsPhrases(t *testing.T) {
	pcm := bytes.Join([][]byte{
		tone(500, 0),
		tone(1200, 6000), tone(1500, 0), // frase 1
		tone(2000, 6000), tone(1500, 0), // frase 2
		tone(90, 8000), tone(1500, 0), // golpe corto: se descarta
	}, nil)
	got := feedAll(NewSegmenter(), pcm)
	if len(got) != 2 {
		t.Fatalf("frases: %d", len(got))
	}
	// voz + ~300 ms de antes + ~700 ms de silencio
	if d := ms(got[0]); d < 2000 || d > 2400 {
		t.Errorf("frase 1 dura %d ms", d)
	}
	if d := ms(got[1]); d < 2800 || d > 3200 {
		t.Errorf("frase 2 dura %d ms", d)
	}
}

func TestSegmenterMaxLength(t *testing.T) {
	got := feedAll(NewSegmenter(), bytes.Join([][]byte{tone(400, 0), tone(12000, 6000)}, nil))
	if len(got) == 0 || ms(got[0]) > 8100 {
		t.Fatalf("tope: %v", len(got))
	}
}

func TestMatchWake(t *testing.T) {
	for in, want := range map[string]string{
		"Tuna.":                        "",
		"Tuna, abrime Android Studio.": "abrime Android Studio.",
		"Che, Tuna, ¿qué hora es?":     "¿qué hora es?",
		"hola tuna poné música":        "poné música",
		" TUNA! bajá el volumen":       "bajá el volumen",
	} {
		got, ok := MatchWake(in)
		if !ok || got != want {
			t.Errorf("%q → %q, %v", in, got, ok)
		}
	}
	for _, in := range []string{"una cosa más", "la luna está linda", "me gusta el atún", "y la tuna de mi abuela", "", "che"} {
		if _, ok := MatchWake(in); ok {
			t.Errorf("%q no debería activar", in)
		}
	}
}

func TestBeepIsWAV(t *testing.T) {
	b := Beep()
	if string(b[:4]) != "RIFF" || len(b) < 44+4000 {
		t.Fatal("pitido inválido")
	}
}
