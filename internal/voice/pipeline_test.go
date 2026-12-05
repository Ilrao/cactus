package voice

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeBins pone en el PATH versiones falsas de los programas de audio que
// anotan cómo se los llamó.
func fakeBins(t *testing.T) (dir, logFile string) {
	t.Helper()
	dir = t.TempDir()
	logFile = filepath.Join(dir, "log")
	scripts := map[string]string{
		// whisper: imprime una transcripción con marcas, como el real
		"whisper-cli": "echo \"whisper $*\" >> " + logFile + "\nprintf ' Che, abrime Android Studio.\\n [música]\\n'\n",
		// piper: lee el texto de stdin y escribe el archivo de --output_file
		"piper-tts": "echo \"piper $*\" >> " + logFile + "\ntexto=$(cat)\necho \"texto: $texto\" >> " + logFile +
			"\nwhile [ $# -gt 0 ]; do [ \"$1\" = --output_file ] && echo RIFF > \"$2\"; shift; done\n",
		"pw-play": "echo \"pw-play $*\" >> " + logFile + "\n",
	}
	for name, body := range scripts {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return dir, logFile
}

func TestTranscribeAndSpeak(t *testing.T) {
	dir, logFile := fakeBins(t)
	cfg := Config{WhisperModel: filepath.Join(dir, "ggml-small.bin"), PiperVoice: filepath.Join(dir, "voz.onnx"), Language: "es"}
	os.WriteFile(cfg.WhisperModel, []byte("x"), 0o644)
	os.WriteFile(cfg.PiperVoice, []byte("x"), 0o644)

	text, err := Transcribe(context.Background(), cfg, tone(1000, 6000))
	if err != nil || text != "Che, abrime Android Studio." {
		t.Fatalf("%q %v", text, err)
	}
	if err := Speak(context.Background(), cfg, "**Dale**, ahí te lo abrí."); err != nil {
		t.Fatal(err)
	}
	log, _ := os.ReadFile(logFile)
	got := string(log)
	for _, want := range []string{"-m " + cfg.WhisperModel, "-l es --no-timestamps --no-prints", "piper --model " + cfg.PiperVoice + " --output_file", "texto: Dale, ahí te lo abrí.", "pw-play /"} {
		if !strings.Contains(got, want) {
			t.Errorf("falta %q en:\n%s", want, got)
		}
	}
}

func TestMissingModels(t *testing.T) {
	fakeBins(t)
	cfg := Config{WhisperModel: "/no/existe.bin", PiperVoice: "/no/existe.onnx"}
	if _, err := Transcribe(context.Background(), cfg, nil); err == nil || !strings.Contains(err.Error(), "cactus setup") {
		t.Fatalf("tiene que decir que falta correr cactus setup: %v", err)
	}
	if err := Speak(context.Background(), cfg, "hola"); err == nil || !strings.Contains(err.Error(), "cactus setup") {
		t.Fatalf("tiene que decir que falta correr cactus setup: %v", err)
	}
}
