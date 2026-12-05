package setup

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/Ilrao/cactus/internal/voice"
)

// voiceFiles son los modelos que necesita la voz de Tuna.
func voiceFiles(home string) [][2]string {
	d := voice.Dir(home)
	return [][2]string{
		{voice.WhisperModelURL, filepath.Join(d, voice.WhisperModelName)},
		{voice.PiperVoiceURL, filepath.Join(d, voice.PiperVoiceName)},
		{voice.PiperVoiceURL + ".json", filepath.Join(d, voice.PiperVoiceName+".json")},
	}
}

// voiceStep descarga los modelos de voz si la voz está activada y faltan.
func voiceStep(ctx context.Context, e Env) ([]string, error) {
	if !has(e.chosen("voice"), "on") {
		return []string{"La voz de Tuna está desactivada"}, nil
	}
	download := e.Download
	if download == nil {
		download = httpDownload
	}
	var out []string
	for _, f := range voiceFiles(e.Home) {
		if _, err := os.Stat(f[1]); err == nil {
			continue
		}
		if err := download(ctx, f[0], f[1]); err != nil {
			return out, fmt.Errorf("no se pudo descargar %s: %w", filepath.Base(f[1]), err)
		}
		out = append(out, "Descargado "+e.rel(f[1]))
	}
	if len(out) == 0 {
		out = []string{"Los modelos de voz ya estaban descargados"}
	}
	return out, nil
}

// httpDownload baja un archivo a un .part y lo renombra al terminar, así
// una descarga cortada no deja un modelo roto.
func httpDownload(ctx context.Context, url, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("respuesta %s", resp.Status)
	}
	tmp := dst + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	fmt.Printf("  Descargando %s (%d MB)…\n", filepath.Base(dst), resp.ContentLength>>20)
	if _, err := io.Copy(f, resp.Body); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}
