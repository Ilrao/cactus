package voice

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Entrenar una voz propia: afina (fine-tuning) una voz "medium" de Piper con
// grabaciones de una persona, con el código de entrenamiento de piper1-gpl.
// Todo queda en TrainDir y corre como usuario: un entorno de Python con
// PyTorch armado con uv, que elige solo CUDA, ROCm o CPU.

// PiperRepo y PiperTag fijan la versión del entrenamiento: la misma que
// el Piper que habla (paquete piper-tts-whl), para que las voces suenen
// igual que al entrenarlas.
const (
	PiperRepo = "https://github.com/OHF-Voice/piper1-gpl.git"
	PiperTag  = "v1.8.0"
	// trainPython es la versión de Python del entorno: la que soportan
	// piper1-gpl y todas sus dependencias, aunque Arch tenga una más nueva.
	trainPython = "3.12"
	// espeakVoice es la fonetización: castellano de América Latina.
	espeakVoice = "es-419"
)

// Base es un checkpoint de Piper desde el que se afina. Tiene que ser
// "medium" (22050 Hz) y conviene que sea del mismo idioma.
type Base struct {
	ID    string
	Label string
	URL   string
}

const checkpointsBase = "https://huggingface.co/datasets/rhasspy/piper-checkpoints/resolve/main/"

// Bases son los checkpoints en castellano (unos 850 MB cada uno). Los dos
// se entrenaron con MRD, así que se afina con MRD también.
var Bases = []Base{
	{ID: "ald", Label: "Ald (hombre, mexicano)", URL: checkpointsBase + "es/es_MX/ald/medium/epoch=3799-step=114000.ckpt"},
	{ID: "davefx", Label: "Dave (hombre, España)", URL: checkpointsBase + "es/es_ES/davefx/medium/epoch=1999-step=92000.ckpt"},
}

// FindBase busca un checkpoint por ID.
func FindBase(id string) (Base, bool) {
	for _, b := range Bases {
		if b.ID == id {
			return b, true
		}
	}
	return Base{}, false
}

// TrainDir es donde vive el entorno de entrenamiento y cada corrida.
func TrainDir(home string) string { return filepath.Join(Dir(home), "train") }

// TrainTools son los programas que hacen falta, con su paquete de Arch.
var TrainTools = [][2]string{{"git", "git"}, {"uv", "uv"}, {"cmake", "cmake"}, {"ninja", "ninja"}, {"gcc", "base-devel"}}

// MissingTrainPackages devuelve los paquetes que faltan para entrenar.
func MissingTrainPackages(lookPath func(string) (string, error)) []string {
	var out []string
	for _, t := range TrainTools {
		if _, err := lookPath(t[0]); err != nil {
			out = append(out, t[1])
		}
	}
	return out
}

// Trainer prepara el entorno, entrena y exporta una voz.
type Trainer struct {
	Home      string
	Name      string  // nombre de la voz (CheckName)
	Dataset   Dataset // grabaciones
	Base      Base
	Epochs    int // vueltas sobre el dataset
	BatchSize int
	Out       io.Writer
	// Exec corre un programa en dir mostrando su salida. Download baja un
	// archivo. Se reemplazan en los tests.
	Exec     func(ctx context.Context, dir string, name string, args ...string) error
	Download func(ctx context.Context, url, dst string) error
}

func (t *Trainer) src() string    { return filepath.Join(TrainDir(t.Home), "piper1-gpl") }
func (t *Trainer) python() string { return filepath.Join(t.src(), ".venv", "bin", "python") }

// RunDir es la carpeta de la corrida: caché, config y checkpoints.
func (t *Trainer) RunDir() string { return filepath.Join(TrainDir(t.Home), "runs", t.Name) }

func (t *Trainer) baseCkpt() string {
	return filepath.Join(TrainDir(t.Home), "base", t.Base.ID+".ckpt")
}

func (t *Trainer) step(msg string) { fmt.Fprintln(t.Out, "\x1b[1m› "+msg+"\x1b[0m") }

// readyMark dice que el entorno quedó armado para esa versión.
func (t *Trainer) readyMark() string { return filepath.Join(t.src(), ".venv", ".cactus-ready") }

// Setup clona piper1-gpl, arma el entorno de Python y compila sus
// extensiones. Si ya estaba listo para PiperTag, no hace nada.
func (t *Trainer) Setup(ctx context.Context) error {
	if b, err := os.ReadFile(t.readyMark()); err == nil && strings.TrimSpace(string(b)) == PiperTag {
		return nil
	}
	if _, err := os.Stat(filepath.Join(t.src(), ".git")); err != nil {
		t.step("Bajando el entrenamiento de Piper " + PiperTag)
		if err := os.MkdirAll(TrainDir(t.Home), 0o755); err != nil {
			return err
		}
		if err := t.Exec(ctx, TrainDir(t.Home), "git", "clone", "--depth", "1", "--branch", PiperTag, PiperRepo, t.src()); err != nil {
			return fmt.Errorf("git clone: %w", err)
		}
	}
	t.step("Armando el entorno de Python " + trainPython + " con PyTorch (varios GB; tarda la primera vez)")
	steps := [][]string{
		{"uv", "venv", "--allow-existing", "--seed", "--python", trainPython, ".venv"},
		// --torch-backend auto: CUDA con NVIDIA, ROCm con AMD, si no CPU.
		{"uv", "pip", "install", "--python", t.python(), "--torch-backend", "auto", "-e", ".[train]", "scikit-build<1", "cmake", "ninja"},
		// espeakbridge (fonetización) y monotonic_align, como dice TRAINING.md.
		{t.python(), "setup.py", "build_ext", "--inplace"},
		{"./build_monotonic_align.sh"},
	}
	for _, s := range steps {
		if err := t.Exec(ctx, t.src(), s[0], s[1:]...); err != nil {
			return fmt.Errorf("%s: %w", strings.Join(s, " "), err)
		}
	}
	if err := os.MkdirAll(filepath.Dir(t.readyMark()), 0o755); err != nil {
		return err
	}
	return os.WriteFile(t.readyMark(), []byte(PiperTag+"\n"), 0o644)
}

// FetchBase baja el checkpoint de partida si falta.
func (t *Trainer) FetchBase(ctx context.Context) error {
	if _, err := os.Stat(t.baseCkpt()); err == nil {
		return nil
	}
	t.step("Bajando la voz de partida: " + t.Base.Label)
	return t.Download(ctx, t.Base.URL, t.baseCkpt())
}

// LastCheckpoint es el último checkpoint de la corrida, para seguir si se
// cortó. "" si todavía no hay.
func (t *Trainer) LastCheckpoint() string {
	m, _ := filepath.Glob(filepath.Join(t.RunDir(), "lightning_logs", "version_*", "checkpoints", "last.ckpt"))
	newest, when := "", int64(0)
	for _, f := range m {
		if st, err := os.Stat(f); err == nil && st.ModTime().UnixNano() > when {
			newest, when = f, st.ModTime().UnixNano()
		}
	}
	return newest
}

// trainArgs arma `python -m piper.train fit`. La primera vez parte de la
// base con warmstart (copia los pesos que coinciden y arranca el
// optimizador de cero, que es lo que piden los checkpoints con MRD); si se
// cortó, sigue desde resume con todo su estado.
func (t *Trainer) trainArgs(resume string) []string {
	run := t.RunDir()
	args := []string{
		"-m", "piper.train", "fit",
		"--data.voice_name", t.Name,
		"--data.csv_path", t.Dataset.Metadata(),
		"--data.audio_dir", t.Dataset.Wavs(),
		"--model.sample_rate", strconv.Itoa(TrainRate),
		"--data.espeak_voice", espeakVoice,
		"--data.cache_dir", filepath.Join(run, "cache"),
		"--data.config_path", filepath.Join(run, t.Name+".onnx.json"),
		"--data.batch_size", strconv.Itoa(t.BatchSize),
		"--model.use_mrd", "true",
		// La métrica de calidad (UTMOS) baja y ejecuta código de otro repo
		// con torch.hub: no se usa. Los checkpoints se eligen por val_mel.
		"--model.mos_metric", "none",
		"--trainer.max_epochs", strconv.Itoa(t.Epochs),
		// Validar (y guardar) cada 10 vueltas: con pocos datos, guardar en
		// cada una llena el disco y no aporta.
		"--trainer.check_val_every_n_epoch", "10",
		"--trainer.default_root_dir", run,
	}
	if resume != "" {
		return append(args, "--ckpt_path", resume)
	}
	return append(args, "--model.warmstart_ckpt", t.baseCkpt())
}

// Train entrena (o sigue entrenando) hasta Epochs.
func (t *Trainer) Train(ctx context.Context) error {
	if err := os.MkdirAll(t.RunDir(), 0o755); err != nil {
		return err
	}
	resume := t.LastCheckpoint()
	if resume != "" {
		t.step("Sigo el entrenamiento desde " + resume)
	} else {
		t.step(fmt.Sprintf("Entrenando %q: %d vueltas sobre tus grabaciones", t.Name, t.Epochs))
	}
	return t.Exec(ctx, t.src(), t.python(), t.trainArgs(resume)...)
}

// Export pasa el último checkpoint a ONNX y deja la voz en Dir, lista para
// cactus tuna voice set. Devuelve la ruta del .onnx.
func (t *Trainer) Export(ctx context.Context) (string, error) {
	ckpt := t.LastCheckpoint()
	if ckpt == "" {
		return "", errors.New("la corrida no dejó ningún checkpoint")
	}
	conf := filepath.Join(t.RunDir(), t.Name+".onnx.json")
	if _, err := os.Stat(conf); err != nil {
		return "", fmt.Errorf("falta %s, que escribe el entrenamiento", conf)
	}
	t.step("Exportando la voz")
	onnx := VoicePath(t.Home, t.Name)
	if err := os.MkdirAll(filepath.Dir(onnx), 0o755); err != nil {
		return "", err
	}
	tmp := onnx + ".part"
	if err := t.Exec(ctx, t.src(), t.python(), "-m", "piper.train.export_onnx", "--checkpoint", ckpt, "--output-file", tmp); err != nil {
		os.Remove(tmp)
		return "", fmt.Errorf("export_onnx: %w", err)
	}
	b, err := os.ReadFile(conf)
	if err != nil {
		return "", err
	}
	if !json.Valid(b) {
		return "", fmt.Errorf("%s no es JSON válido", conf)
	}
	if err := os.WriteFile(onnx+".json", b, 0o644); err != nil {
		return "", err
	}
	return onnx, os.Rename(tmp, onnx)
}

// Runs lista las voces con una corrida de entrenamiento empezada.
func Runs(home string) []string {
	m, _ := filepath.Glob(filepath.Join(TrainDir(home), "runs", "*"))
	var out []string
	for _, d := range m {
		if st, err := os.Stat(d); err == nil && st.IsDir() {
			out = append(out, filepath.Base(d))
		}
	}
	sort.Strings(out)
	return out
}

// ExecTo devuelve un Exec que muestra la salida en out.
func ExecTo(out io.Writer) func(ctx context.Context, dir, name string, args ...string) error {
	return func(ctx context.Context, dir, name string, args ...string) error {
		c := exec.CommandContext(ctx, name, args...)
		c.Dir, c.Stdout, c.Stderr = dir, out, out
		// Sin esto, Ctrl+C mata a Python sin que Lightning guarde nada;
		// con Interrupt, Lightning corta prolijo.
		c.Cancel = func() error { return c.Process.Signal(os.Interrupt) }
		return c.Run()
	}
}
