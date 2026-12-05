package voice

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// speech arma audio a rate Hz: tramos de "voz" (senoidal fuerte) y de
// silencio (ruido de fondo bajo), en milisegundos alternados.
func speech(rate int, parts ...int) []byte {
	var b bytes.Buffer
	for k, ms := range parts {
		n := rate * ms / 1000
		for i := 0; i < n; i++ {
			v := float64((i*7919)%61 - 30) // ruido de fondo
			if k%2 == 0 {
				v += 7000 * math.Sin(2*math.Pi*180*float64(i)/float64(rate))
			}
			binary.Write(&b, binary.LittleEndian, int16(v))
		}
	}
	return b.Bytes()
}

func spanDurs(spans []Span) []time.Duration {
	var out []time.Duration
	for _, s := range spans {
		out = append(out, s.dur().Round(100*time.Millisecond))
	}
	return out
}

func TestSegmentByPauses(t *testing.T) {
	// voz 3 s, pausa 1 s, voz 2.5 s, pausa 0.5 s, voz 4 s, pausa 1 s.
	spans := Segment(speech(SampleRate, 3000, 1000, 2500, 500, 4000, 1000))
	if len(spans) != 3 {
		t.Fatalf("frases: %v", spanDurs(spans))
	}
	// Cada una con su margen de 150 ms de cada lado (la primera empieza
	// con el audio, así que antes no tiene).
	for i, want := range []time.Duration{3150 * time.Millisecond, 2800 * time.Millisecond, 4300 * time.Millisecond} {
		if d := spans[i].dur(); d < want-60*time.Millisecond || d > want+60*time.Millisecond {
			t.Errorf("frase %d dura %v, quiero ~%v", i, d, want)
		}
	}
}

func TestSegmentMergesShortAndDropsTiny(t *testing.T) {
	// "Sí" (0.6 s) + pausa breve + frase: se juntan. Un golpe de 0.2 s
	// suelto al final se descarta.
	spans := Segment(speech(SampleRate, 600, 400, 2000, 1500, 200, 1500))
	if len(spans) != 1 || spans[0].dur() < 3*time.Second {
		t.Fatalf("frases: %v", spanDurs(spans))
	}
}

func TestSegmentSplitsLong(t *testing.T) {
	// 20 s de voz con pausas cortas (150 ms) cada 5 s: se corta en esas.
	spans := Segment(speech(SampleRate, 5000, 150, 5000, 150, 5000, 150, 5000, 1000))
	if len(spans) < 2 {
		t.Fatalf("frases: %v", spanDurs(spans))
	}
	for _, s := range spans {
		if s.dur() > segMaxLen+time.Second {
			t.Errorf("quedó una frase de %v", s.dur())
		}
	}
	// Voz continua de 20 s sin ninguna pausa: no se corta a mitad de palabra.
	if spans := Segment(speech(SampleRate, 20000, 1000)); len(spans) != 0 {
		t.Fatalf("sin pausas no se puede cortar bien: %v", spanDurs(spans))
	}
	if Segment(speech(SampleRate, 0, 5000)) != nil {
		t.Fatal("silencio solo: ninguna frase")
	}
}

func TestPlausible(t *testing.T) {
	cases := []struct {
		text string
		d    time.Duration
		ok   bool
	}{
		{"Hola, ¿cómo andás?", 1500 * time.Millisecond, true},
		{"", 2 * time.Second, false},
		{"...", 2 * time.Second, false},
		{"Sí", 5 * time.Second, false}, // muy poco para 5 s: whisper no entendió
		{strings.Repeat("palabra ", 30), 2 * time.Second, false},
	}
	for _, c := range cases {
		if plausible(c.text, c.d) != c.ok {
			t.Errorf("%q en %v: quiero %v", c.text, c.d, c.ok)
		}
	}
}

func TestImport(t *testing.T) {
	ds := Dataset{Dir: t.TempDir()}
	// Ya había una frase grabada y una importada antes.
	ds.Save(0, "Grabada.", speech(TrainRate, 1000))
	ds.SaveAs("import-0007.wav", "De otro audio.", speech(TrainRate, 1000))
	parts := []int{3000, 1000, 2500, 1000, 3000, 1000}
	var rates []int
	texts := []string{"Primera frase, bastante larga.", "", "Tercera | con barra."}
	call := 0
	im := &Importer{
		Dataset: ds, Out: io.Discard,
		Decode: func(_ context.Context, path string, rate int) ([]byte, error) {
			rates = append(rates, rate)
			return speech(rate, parts...), nil
		},
		Transcribe: func(_ context.Context, pcm []byte) (string, error) {
			call++
			return texts[call-1], nil
		},
	}
	res, err := im.Import(context.Background(), "/audio.wav")
	if err != nil {
		t.Fatal(err)
	}
	if len(rates) != 2 || rates[0] != SampleRate || rates[1] != TrainRate {
		t.Fatalf("decodificó a %v", rates)
	}
	if res.Clips != 2 || res.Skipped != 1 {
		t.Fatalf("%+v", res)
	}
	meta, _ := os.ReadFile(ds.Metadata())
	want := "0001.wav|Grabada.\nimport-0007.wav|De otro audio.\nimport-0008.wav|Primera frase, bastante larga.\nimport-0009.wav|Tercera , con barra.\n"
	if string(meta) != want {
		t.Fatalf("metadata.csv:\n%s", meta)
	}
	// El audio guardado es a TrainRate y dura lo mismo que el tramo.
	st, err := os.Stat(filepath.Join(ds.Wavs(), "import-0008.wav"))
	if err != nil {
		t.Fatal(err)
	}
	if d := time.Duration(st.Size()-44) * time.Second / (2 * TrainRate); d < 3050*time.Millisecond || d > 3250*time.Millisecond {
		t.Fatalf("la frase guardada dura %v", d)
	}
	if n, _, err := ds.Check(); err != nil || n != 4 {
		t.Fatalf("check: %d %v", n, err)
	}
}
