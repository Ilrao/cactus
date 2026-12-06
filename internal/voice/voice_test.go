package voice

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"strings"
	"testing"
)

// tone genera ms milisegundos de una senoidal (amp 0 = silencio con un
// poco de ruido).
func tone(ms int, amp float64) []byte {
	n := SampleRate * ms / 1000
	b := make([]byte, n*2)
	for i := 0; i < n; i++ {
		v := amp*math.Sin(2*math.Pi*220*float64(i)/SampleRate) + float64((i*7919)%41-20)
		binary.LittleEndian.PutUint16(b[2*i:], uint16(int16(v)))
	}
	return b
}

func audio(parts ...[]byte) *bytes.Reader { return bytes.NewReader(bytes.Join(parts, nil)) }

func TestListenStopsAfterSilence(t *testing.T) {
	r := audio(tone(500, 0), tone(1500, 6000), tone(3000, 0))
	pcm, err := listen(r, NewVAD(), nil)
	if err != nil {
		t.Fatal(err)
	}
	// 0,5 s de ruido + 1,5 s de voz + ~1,2 s de silencio
	got := len(pcm) / 2 * 1000 / SampleRate
	if got < 3000 || got > 3400 {
		t.Fatalf("grabó %d ms", got)
	}
}

func TestListenNoSpeech(t *testing.T) {
	_, err := listen(audio(tone(8000, 0)), NewVAD(), nil)
	if !errors.Is(err, ErrNoSpeech) {
		t.Fatalf("err = %v", err)
	}
}

func TestListenMaxLength(t *testing.T) {
	v := NewVAD()
	v.MaxMs = 2000
	pcm, err := listen(audio(tone(300, 0), tone(5000, 6000)), v, nil)
	if err != nil || len(pcm)/2*1000/SampleRate > 2100 {
		t.Fatalf("%d ms, %v", len(pcm)/2*1000/SampleRate, err)
	}
}

func TestListenAdaptsToNoisyRoom(t *testing.T) {
	// Ruido fuerte de fondo: no tiene que confundirlo con voz.
	_, err := listen(audio(tone(8000, 900)), NewVAD(), nil)
	if !errors.Is(err, ErrNoSpeech) {
		t.Fatalf("el ruido parejo no es voz: %v", err)
	}
}

func TestWAVHeader(t *testing.T) {
	var b bytes.Buffer
	WriteWAV(&b, make([]byte, 3200), SampleRate)
	h := b.Bytes()
	if string(h[0:4]) != "RIFF" || string(h[8:12]) != "WAVE" || binary.LittleEndian.Uint32(h[24:]) != SampleRate || binary.LittleEndian.Uint32(h[40:]) != 3200 || len(h) != 44+3200 {
		t.Fatal("cabecera WAV incorrecta")
	}
}

func TestCleanTranscript(t *testing.T) {
	got := cleanTranscript(" Che, abrime Android Studio.\n [música] (risas)\n")
	if got != "Che, abrime Android Studio." {
		t.Fatalf("%q", got)
	}
}

func TestWhisperArgs(t *testing.T) {
	got := strings.Join(whisperArgs("", "/m.bin", "", "/a.wav"), " ")
	if got != "-m /m.bin -f /a.wav -l es --no-timestamps --no-prints" {
		t.Fatalf("%q", got)
	}
	if got := strings.Join(whisperArgs("es", "/b.bin", "Tuna", "/a.wav"), " "); !strings.HasSuffix(got, "--prompt Tuna") {
		t.Fatalf("%q", got)
	}
}

func TestSpeakable(t *testing.T) {
	got := speakable("**Listo**: abrí [Firefox](https://x).\n- uno\n- dos")
	if got != "Listo: abrí Firefox. uno. dos" {
		t.Fatalf("%q", got)
	}
}
