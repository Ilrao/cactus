package voice

import (
	"context"
	"fmt"
	"io"
	"math"
	"os/exec"
	"sort"
	"strings"
	"time"

	"github.com/oarpy/cactus/internal/i18n"
)

// Importar un audio largo (una charla, un audio de WhatsApp, una grabación
// de un rato) como dataset: se corta en frases por las pausas, cada frase
// se transcribe con whisper y se guarda a TrainRate. Es para grabaciones
// propias o de alguien que esté de acuerdo.

// Span es un tramo de habla, en muestras a SampleRate (16 kHz).
type Span struct{ Start, End int }

func (s Span) dur() time.Duration { return samplesDur(s.End - s.Start) }

func samplesDur(n int) time.Duration { return time.Duration(n) * time.Second / SampleRate }

const (
	segFrameMs   = 20
	segFrame     = SampleRate * segFrameMs / 1000
	segPad       = SampleRate * 150 / 1000 // margen antes y después de cada frase
	segMinPause  = 300 * time.Millisecond  // pausa que separa frases
	segMinLen    = 800 * time.Millisecond  // más corto no sirve para entrenar
	segTargetLen = 2 * time.Second         // las más cortas se juntan con la siguiente
	segMaxLen    = 12 * time.Second        // más largas se vuelven a cortar
	segMergeGap  = 800 * time.Millisecond  // pausa máxima para juntar dos frases
)

// Segment corta audio s16le mono a 16 kHz en frases. El umbral de voz se
// calcula con la energía de todo el audio: el ruido de fondo es el piso y
// es voz lo que lo supera por un 10 % de la distancia hasta la voz fuerte.
func Segment(pcm []byte) []Span {
	n := len(pcm) / 2 / segFrame
	if n == 0 {
		return nil
	}
	energy := make([]float64, n)
	for i := range energy {
		energy[i] = rms(pcm[i*segFrame*2 : (i+1)*segFrame*2])
	}
	sorted := append([]float64(nil), energy...)
	sort.Float64s(sorted)
	loud := sorted[n*95/100]
	// Si casi no hay pausas (una charla de corrido), el percentil bajo
	// también es voz: el piso queda, como mucho, 20 dB debajo de la voz.
	floor := math.Min(sorted[n*10/100], loud*0.1)
	thr := floor + 0.1*(loud-floor)
	if thr < 150 {
		thr = 150 // audio casi mudo: no inventar frases del ruido
	}
	voiced := make([]bool, n)
	for i, e := range energy {
		voiced[i] = e > thr
	}
	var spans []Span
	for _, s := range splitVoiced(voiced, 0, n, segMinPause) {
		spans = append(spans, fitLength(voiced, s, segMinPause)...)
	}
	spans = mergeShort(spans)
	samples := len(pcm) / 2
	var out []Span
	for _, s := range spans {
		s = Span{max(s.Start*segFrame-segPad, 0), min(s.End*segFrame+segPad, samples)}
		if s.dur() >= segMinLen {
			out = append(out, s)
		}
	}
	return out
}

// splitVoiced devuelve los tramos con voz (en cuadros) entre from y to,
// separados por pausas de al menos pause.
func splitVoiced(voiced []bool, from, to int, pause time.Duration) []Span {
	minRun := int(pause / (segFrameMs * time.Millisecond))
	var out []Span
	start, silence := -1, 0
	for i := from; i < to; i++ {
		if voiced[i] {
			if start < 0 {
				start = i
			}
			silence = 0
			continue
		}
		if start < 0 {
			continue
		}
		silence++
		if silence >= minRun {
			out = append(out, Span{start, i - silence + 1})
			start, silence = -1, 0
		}
	}
	if start >= 0 {
		out = append(out, Span{start, to - silence})
	}
	return out
}

// fitLength vuelve a cortar un tramo demasiado largo con pausas cada vez
// más cortas. Si ni así entra, se descarta: cortar a mitad de palabra
// enseña mal a la voz.
func fitLength(voiced []bool, s Span, pause time.Duration) []Span {
	if frameDur(s.End-s.Start) <= segMaxLen {
		return []Span{s}
	}
	if pause <= 100*time.Millisecond {
		return nil
	}
	var out []Span
	for _, p := range splitVoiced(voiced, s.Start, s.End, pause/2) {
		out = append(out, fitLength(voiced, p, pause/2)...)
	}
	return out
}

func frameDur(frames int) time.Duration { return time.Duration(frames) * segFrameMs * time.Millisecond }

// mergeShort junta frases cortas con la siguiente si la pausa es breve y
// el resultado no se pasa de largo, para que queden oraciones enteras.
func mergeShort(spans []Span) []Span {
	var out []Span
	for _, s := range spans {
		if k := len(out) - 1; k >= 0 {
			last := out[k]
			if frameDur(last.End-last.Start) < segTargetLen && frameDur(s.Start-last.End) <= segMergeGap && frameDur(s.End-last.Start) <= segMaxLen {
				out[k].End = s.End
				continue
			}
		}
		out = append(out, s)
	}
	return out
}

// Importer arma un dataset a partir de un audio largo.
type Importer struct {
	Dataset Dataset
	Out     io.Writer
	// Decode pasa el audio a s16le mono a la frecuencia pedida.
	Decode func(ctx context.Context, path string, rate int) ([]byte, error)
	// Transcribe pasa a texto una frase (s16le mono a 16 kHz).
	Transcribe func(ctx context.Context, pcm []byte) (string, error)
}

// NewImporter usa ffmpeg para leer el audio y whisper con el modelo de
// pedidos (el más preciso) para transcribir.
func NewImporter(ds Dataset, cfg Config, out io.Writer) *Importer {
	return &Importer{
		Dataset: ds, Out: out, Decode: DecodeAudio,
		Transcribe: func(ctx context.Context, pcm []byte) (string, error) {
			return TranscribeWith(ctx, cfg, cfg.WhisperModel, "", pcm)
		},
	}
}

// DecodeAudio lee cualquier audio que entienda ffmpeg (wav, mp3, ogg, opus,
// m4a…) como s16le mono a rate Hz.
func DecodeAudio(ctx context.Context, path string, rate int) ([]byte, error) {
	out, err := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-v", "error", "-i", path,
		"-ac", "1", "-ar", fmt.Sprint(rate), "-f", "s16le", "-").Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok && len(ee.Stderr) > 0 {
			return nil, i18n.Errorf("ffmpeg no pudo leer %s: %s", path, strings.TrimSpace(string(ee.Stderr)))
		}
		return nil, i18n.Errorf("ffmpeg no pudo leer %s: %w", path, err)
	}
	return out, nil
}

// ImportResult resume una importación.
type ImportResult struct {
	Clips   int           // frases guardadas
	Dur     time.Duration // lo que suman
	Skipped int           // frases descartadas (sin texto o dudosas)
}

// Import corta el audio, transcribe cada frase y las suma al dataset (las
// que ya estaban, de grabaciones o de otro audio, quedan).
func (im *Importer) Import(ctx context.Context, path string) (ImportResult, error) {
	var res ImportResult
	pcm16, err := im.Decode(ctx, path, SampleRate)
	if err != nil {
		return res, err
	}
	pcmTrain, err := im.Decode(ctx, path, TrainRate)
	if err != nil {
		return res, err
	}
	spans := Segment(pcm16)
	if len(spans) == 0 {
		return res, i18n.Errorf("no encontré voz en %s", path)
	}
	total := samplesDur(len(pcm16) / 2)
	fmt.Fprint(im.Out, i18n.Tf("%s de audio, %d frases. Transcribiendo…\n", total.Round(time.Second), len(spans)))
	next, err := im.Dataset.nextImport()
	if err != nil {
		return res, err
	}
	for i, s := range spans {
		if err := ctx.Err(); err != nil {
			return res, err
		}
		text, err := im.Transcribe(ctx, pcm16[s.Start*2:s.End*2])
		if err != nil {
			return res, err
		}
		text = strings.TrimSpace(strings.ReplaceAll(text, "|", ","))
		if !plausible(text, s.dur()) {
			res.Skipped++
			fmt.Fprint(im.Out, i18n.Tf("  [%d/%d] descartada (%s): %q\n", i+1, len(spans), s.dur().Round(100*time.Millisecond), text))
			continue
		}
		// El mismo tramo, en el audio a TrainRate.
		a := min(s.Start*TrainRate/SampleRate, len(pcmTrain)/2)
		b := min(s.End*TrainRate/SampleRate, len(pcmTrain)/2)
		name := fmt.Sprintf("import-%04d.wav", next)
		if err := im.Dataset.SaveAs(name, text, pcmTrain[a*2:b*2]); err != nil {
			return res, err
		}
		next++
		res.Clips++
		res.Dur += s.dur()
		fmt.Fprintf(im.Out, "  [%d/%d] %s\n", i+1, len(spans), text)
	}
	return res, nil
}

// plausible descarta lo que whisper no entendió o inventó: sin texto, o
// con demasiadas o muy pocas letras para lo que dura (en castellano se
// dicen entre 8 y 20 letras por segundo; se deja margen).
func plausible(text string, d time.Duration) bool {
	letters := 0
	for _, r := range text {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || strings.ContainsRune("áéíóúüñÁÉÍÓÚÜÑ", r) {
			letters++
		}
	}
	if letters < 2 {
		return false
	}
	perSec := float64(letters) / d.Seconds()
	return perSec >= 3 && perSec <= 30
}

// nextImport es el número que sigue para los archivos import-NNNN.wav.
func (d Dataset) nextImport() (int, error) {
	entries, err := d.Entries()
	if err != nil {
		return 0, err
	}
	next := 1
	for name := range entries {
		var n int
		if _, err := fmt.Sscanf(name, "import-%04d.wav", &n); err == nil && n >= next {
			next = n + 1
		}
	}
	return next, nil
}
