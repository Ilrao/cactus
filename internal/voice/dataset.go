package voice

import (
	"bufio"
	"bytes"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/oarpy/cactus/internal/i18n"
)

// TrainRate es la frecuencia de las grabaciones para entrenar: la de las
// voces "medium" de Piper, que son las que se pueden afinar.
const TrainRate = 22050

//go:embed phrases.txt
var phrasesText string

// Phrases son las frases para leer en voz alta al grabar una voz: cortas,
// en rioplatense, con preguntas, exclamaciones, números y todos los sonidos
// del castellano.
func Phrases() []string {
	var out []string
	for _, l := range strings.Split(phrasesText, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

// DatasetsDir es donde se guardan las grabaciones de cada voz.
func DatasetsDir(home string) string { return filepath.Join(Dir(home), "datasets") }

// Dataset es una carpeta con wavs/ y metadata.csv ("archivo.wav|texto"),
// el formato que entrena Piper.
type Dataset struct{ Dir string }

func (d Dataset) Metadata() string { return filepath.Join(d.Dir, "metadata.csv") }
func (d Dataset) Wavs() string     { return filepath.Join(d.Dir, "wavs") }

// Entries lee metadata.csv: archivo → texto.
func (d Dataset) Entries() (map[string]string, error) {
	f, err := os.Open(d.Metadata())
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		file, text, ok := strings.Cut(sc.Text(), "|")
		if ok && strings.TrimSpace(text) != "" {
			out[file] = text
		}
	}
	return out, sc.Err()
}

// Check revisa que el dataset se pueda entrenar: que cada línea tenga su
// audio. Devuelve cuántas frases hay y cuánto duran.
func (d Dataset) Check() (n int, dur time.Duration, err error) {
	entries, err := d.Entries()
	if err != nil {
		return 0, 0, err
	}
	for file := range entries {
		st, err := os.Stat(filepath.Join(d.Wavs(), file))
		if err != nil {
			return 0, 0, i18n.Errorf("metadata.csv nombra %s, que no está en %s", file, d.Wavs())
		}
		n++
		if strings.HasSuffix(file, ".wav") && st.Size() > 44 {
			// Aproximado: s16 mono a 22050 Hz (lo que graba cactus).
			dur += time.Duration(st.Size()-44) * time.Second / (2 * TrainRate)
		}
	}
	return n, dur, nil
}

// clipName es el archivo de la frase i (desde 0).
func clipName(i int) string { return fmt.Sprintf("%04d.wav", i+1) }

// Save guarda la grabación de la frase i y la anota en metadata.csv. Si la
// frase ya estaba (se volvió a grabar), reemplaza el audio y no la repite.
func (d Dataset) Save(i int, text string, pcm []byte) error {
	return d.SaveAs(clipName(i), text, pcm)
}

// SaveAs guarda pcm (s16le mono a TrainRate) como wavs/name con su texto.
func (d Dataset) SaveAs(name, text string, pcm []byte) error {
	if err := os.MkdirAll(d.Wavs(), 0o755); err != nil {
		return err
	}
	f, err := os.Create(filepath.Join(d.Wavs(), name))
	if err != nil {
		return err
	}
	if err := WriteWAV(f, pcm, TrainRate); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	entries, err := d.Entries()
	if err != nil {
		return err
	}
	if _, ok := entries[name]; ok {
		return nil
	}
	m, err := os.OpenFile(d.Metadata(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(m, "%s|%s\n", name, text); err != nil {
		m.Close()
		return err
	}
	return m.Close()
}

// Recorder graba frases para entrenar una voz, una por una, y sigue donde
// quedó si se corta. Las funciones se reemplazan en los tests.
type Recorder struct {
	Dataset Dataset
	Phrases []string
	In      io.Reader
	Out     io.Writer
	// Record graba hasta que stop se cierra y devuelve s16le mono a TrainRate.
	Record func(ctx context.Context, stop <-chan struct{}) ([]byte, error)
	Play   func(ctx context.Context, wav []byte) error
}

// NewRecorder graba con el micrófono real (parecord) y reproduce con pw-play.
func NewRecorder(ds Dataset, in io.Reader, out io.Writer) *Recorder {
	return &Recorder{Dataset: ds, Phrases: Phrases(), In: in, Out: out, Record: recordUntil, Play: PlayWAV}
}

// Run muestra las frases que faltan. Por cada una: Enter graba, Enter
// corta; después Enter guarda, r repite, e escucha. s saltea, q sale.
func (r *Recorder) Run(ctx context.Context) error {
	entries, err := r.Dataset.Entries()
	if err != nil {
		return err
	}
	in := bufio.NewReader(r.In)
	ask := func(prompt string) (string, error) {
		fmt.Fprint(r.Out, prompt)
		l, err := in.ReadString('\n')
		if err != nil && l == "" {
			return "", err
		}
		return strings.ToLower(strings.TrimSpace(l)), nil
	}
	done := len(entries)
	for i, text := range r.Phrases {
		if _, ok := entries[clipName(i)]; ok {
			continue
		}
		fmt.Fprint(r.Out, i18n.Tf("\nFrase %d de %d (%d grabadas)\n  \x1b[1m%s\x1b[0m\n", i+1, len(r.Phrases), done, text))
		a, err := ask(i18n.T("[Enter] grabar · s saltear · q terminar: "))
		if err != nil || a == "q" {
			return r.summary(done)
		}
		if a == "s" {
			continue
		}
		for {
			pcm, err := r.take(ctx, in)
			if err != nil {
				return err
			}
			if warn := checkTake(pcm); warn != "" {
				fmt.Fprintln(r.Out, "  "+warn)
			}
			a, err := ask(i18n.T("[Enter] guardar · r repetir · e escuchar · s saltear · q terminar: "))
			for err == nil && a == "e" {
				var wav bytes.Buffer
				_ = WriteWAV(&wav, pcm, TrainRate)
				_ = r.Play(ctx, wav.Bytes())
				a, err = ask(i18n.T("[Enter] guardar · r repetir · e escuchar · s saltear · q terminar: "))
			}
			switch {
			case err != nil || a == "q":
				return r.summary(done)
			case a == "r":
				continue
			case a == "s":
			default:
				if err := r.Dataset.Save(i, text, pcm); err != nil {
					return err
				}
				done++
			}
			break
		}
	}
	return r.summary(done)
}

// take graba una toma: arranca enseguida y corta con Enter.
func (r *Recorder) take(ctx context.Context, in *bufio.Reader) ([]byte, error) {
	stop := make(chan struct{})
	fmt.Fprint(r.Out, i18n.T("  \x1b[31m●\x1b[0m Grabando… leé la frase y apretá Enter al terminar."))
	go func() {
		_, _ = in.ReadString('\n')
		close(stop)
	}()
	pcm, err := r.Record(ctx, stop)
	<-stop
	fmt.Fprintln(r.Out)
	return pcm, err
}

func (r *Recorder) summary(done int) error {
	n, dur, err := r.Dataset.Check()
	if err != nil {
		return err
	}
	fmt.Fprint(r.Out, i18n.Tf("\n%d frases grabadas (%s) en %s.\n", n, dur.Round(time.Second), r.Dataset.Dir))
	if n < MinClips {
		fmt.Fprint(r.Out, i18n.Tf("Para entrenar hacen falta al menos %d. Seguí cuando quieras: arranca donde quedaste.\n", MinClips))
	}
	return nil
}

// MinClips es el mínimo de frases para afinar una voz (con menos, el
// resultado suena roto). Más de cien da bastante mejor resultado.
const MinClips = 50

// checkTake avisa si la toma salió muy corta, muda o saturada.
func checkTake(pcm []byte) string {
	n := len(pcm) / 2
	if n < TrainRate/2 {
		return i18n.T("⚠ Muy corta: ¿se cortó antes de tiempo?")
	}
	peak, clipped := 0, 0
	for i := 0; i+1 < len(pcm); i += 2 {
		s := int(int16(uint16(pcm[i]) | uint16(pcm[i+1])<<8))
		if s < 0 {
			s = -s
		}
		if s > peak {
			peak = s
		}
		if s >= 32000 {
			clipped++
		}
	}
	switch {
	case peak < 1000:
		return i18n.T("⚠ Casi no se escucha nada: revisá el micrófono o acercate.")
	case clipped > n/1000:
		return i18n.T("⚠ Satura: alejate un poco del micrófono o bajale la ganancia.")
	}
	return ""
}

// recordUntil graba con parecord a TrainRate hasta que se cierra stop.
func recordUntil(ctx context.Context, stop <-chan struct{}) ([]byte, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	cmd := exec.CommandContext(ctx, "parecord", "--raw", "--format=s16le", fmt.Sprintf("--rate=%d", TrainRate), "--channels=1")
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, i18n.Errorf("no se pudo grabar (¿está instalado libpulse?): %w", err)
	}
	pcm := make(chan []byte, 1)
	go func() {
		b, _ := io.ReadAll(out)
		pcm <- b
	}()
	select {
	case <-stop:
	case <-ctx.Done():
	}
	_ = cmd.Process.Signal(os.Interrupt)
	b := <-pcm
	_ = cmd.Wait()
	return b[:len(b)&^1], ctx.Err()
}
