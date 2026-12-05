package voice

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type call struct {
	dir  string
	argv []string
}

func fakeTrainer(t *testing.T) (*Trainer, *[]call) {
	t.Helper()
	home := t.TempDir()
	var calls []call
	tr := &Trainer{
		Home: home, Name: "mi-voz", Base: Bases[0], Epochs: 1000, BatchSize: 16, Out: io.Discard,
		Dataset: Dataset{Dir: filepath.Join(DatasetsDir(home), "mi-voz")},
		Exec: func(_ context.Context, dir, name string, args ...string) error {
			calls = append(calls, call{dir, append([]string{name}, args...)})
			return nil
		},
		Download: func(_ context.Context, url, dst string) error {
			calls = append(calls, call{"", []string{"download", url, dst}})
			os.MkdirAll(filepath.Dir(dst), 0o755)
			return os.WriteFile(dst, []byte("x"), 0o644)
		},
	}
	return tr, &calls
}

func argValue(argv []string, flag string) string {
	if i := slices.Index(argv, flag); i >= 0 && i+1 < len(argv) {
		return argv[i+1]
	}
	return ""
}

func TestTrainerSetupOnce(t *testing.T) {
	tr, calls := fakeTrainer(t)
	// El fake de Download escribe "x": esa es la suma que se espera acá.
	old := coreSHA256
	coreSHA256 = "2d711642b726b04401627ca9fbac32f5c8530fb1903cc4db02258717921a4881"
	defer func() { coreSHA256 = old }()
	exec := tr.Exec
	tr.Exec = func(ctx context.Context, dir, name string, args ...string) error {
		if strings.HasSuffix(name, "/cythonize") {
			os.WriteFile(filepath.Join(dir, "core.cpython-312-x86_64-linux-gnu.so"), []byte("so"), 0o644)
		}
		return exec(ctx, dir, name, args...)
	}
	// Un entorno viejo (clon del repo) se borra.
	old1 := filepath.Join(TrainDir(tr.Home), "piper1-gpl", ".venv")
	os.MkdirAll(old1, 0o755)

	if err := tr.Setup(context.Background()); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range *calls {
		got = append(got, strings.Join(c.argv, " "))
	}
	all := strings.Join(got, "\n")
	for _, want := range []string{
		"uv venv --allow-existing --python 3.12 " + tr.env(),
		"--torch-backend auto --only-binary piper-tts piper-tts[train]==" + PiperVersion,
		"download " + coreURL + " " + filepath.Join(tr.monoDir(), "core.pyx"),
		"/cythonize -i core.pyx",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("falta %q en:\n%s", want, all)
		}
	}
	if strings.Contains(all, "-e ") || strings.Contains(all, "git clone") {
		t.Errorf("no se compila piper desde el código:\n%s", all)
	}
	// La extensión queda donde la importa piper: monotonic_align/monotonic_align/core*.so.
	if _, err := os.Stat(filepath.Join(tr.monoDir(), "monotonic_align", "core.cpython-312-x86_64-linux-gnu.so")); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(tr.monoDir(), "/env/lib/python3.12/site-packages/piper/train/vits/monotonic_align") {
		t.Fatalf("monoDir: %s", tr.monoDir())
	}
	if _, err := os.Stat(old1); err == nil {
		t.Fatal("el entorno viejo tenía que borrarse")
	}
	*calls = nil
	if err := tr.Setup(context.Background()); err != nil || len(*calls) != 0 {
		t.Fatalf("la segunda vez no hace nada: %v %v", err, *calls)
	}
}

func TestTrainerSetupBadChecksum(t *testing.T) {
	tr, _ := fakeTrainer(t)
	err := tr.Setup(context.Background())
	if err == nil || !strings.Contains(err.Error(), "suma") {
		t.Fatalf("core.pyx con otra suma tiene que fallar: %v", err)
	}
	if _, err := os.Stat(filepath.Join(tr.monoDir(), "core.pyx")); err == nil {
		t.Fatal("el archivo con otra suma no tiene que quedar")
	}
}

func TestTrainArgs(t *testing.T) {
	tr, calls := fakeTrainer(t)
	if err := tr.FetchBase(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(*calls) != 1 || (*calls)[0].argv[1] != Bases[0].URL {
		t.Fatalf("descarga de la base: %v", *calls)
	}
	*calls = nil
	if err := tr.Train(context.Background()); err != nil {
		t.Fatal(err)
	}
	argv := (*calls)[0].argv
	if argv[0] != tr.python() || strings.Join(argv[1:4], " ") != "-m piper.train fit" {
		t.Fatalf("comando: %v", argv)
	}
	checks := map[string]string{
		"--data.voice_name":          "mi-voz",
		"--data.csv_path":            tr.Dataset.Metadata(),
		"--data.audio_dir":           tr.Dataset.Wavs(),
		"--model.sample_rate":        "22050",
		"--data.espeak_voice":        "es-419",
		"--data.config_path":         filepath.Join(tr.RunDir(), "mi-voz.onnx.json"),
		"--data.batch_size":          "16",
		"--trainer.max_epochs":       "1000",
		"--model.warmstart_ckpt":     tr.baseCkpt(),
		"--model.mos_metric":         "none",
		"--model.use_mrd":            "true",
		"--trainer.default_root_dir": tr.RunDir(),
	}
	for flag, want := range checks {
		if got := argValue(argv, flag); got != want {
			t.Errorf("%s = %q, quiero %q", flag, got, want)
		}
	}
	if slices.Contains(argv, "--ckpt_path") {
		t.Fatal("la primera vez parte de la base, no sigue")
	}

	// Si se cortó, sigue desde el último checkpoint y sin warmstart.
	last := filepath.Join(tr.RunDir(), "lightning_logs", "version_0", "checkpoints", "last.ckpt")
	os.MkdirAll(filepath.Dir(last), 0o755)
	os.WriteFile(last, []byte("x"), 0o644)
	*calls = nil
	tr.Train(context.Background())
	argv = (*calls)[0].argv
	if argValue(argv, "--ckpt_path") != last || slices.Contains(argv, "--model.warmstart_ckpt") {
		t.Fatalf("no sigue desde %s: %v", last, argv)
	}
}

func TestTrainerExport(t *testing.T) {
	tr, calls := fakeTrainer(t)
	if _, err := tr.Export(context.Background()); err == nil {
		t.Fatal("sin checkpoint no hay qué exportar")
	}
	last := filepath.Join(tr.RunDir(), "lightning_logs", "version_3", "checkpoints", "last.ckpt")
	os.MkdirAll(filepath.Dir(last), 0o755)
	os.WriteFile(last, []byte("x"), 0o644)
	os.WriteFile(filepath.Join(tr.RunDir(), "mi-voz.onnx.json"), []byte(`{"audio":{"sample_rate":22050}}`), 0o644)
	tr.Exec = func(_ context.Context, dir, name string, args ...string) error {
		*calls = append(*calls, call{dir, append([]string{name}, args...)})
		return os.WriteFile(argValue(args, "--output-file"), []byte("onnx"), 0o644)
	}
	onnx, err := tr.Export(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if onnx != VoicePath(tr.Home, "mi-voz") || argValue((*calls)[0].argv, "--checkpoint") != last {
		t.Fatalf("export: %s %v", onnx, *calls)
	}
	// Con el exportador de TorchScript (el nuevo pide onnxscript).
	if script := argValue((*calls)[0].argv, "-c"); !strings.Contains(script, "dynamo=False") || !strings.Contains(script, `"piper.train.export_onnx"`) {
		t.Fatalf("script de exportación: %q", script)
	}
	if !slices.Contains(Installed(tr.Home), "mi-voz") {
		t.Fatal("la voz exportada tiene que quedar instalada")
	}
	if !slices.Equal(Runs(tr.Home), []string{"mi-voz"}) {
		t.Fatalf("corridas: %v", Runs(tr.Home))
	}
}
