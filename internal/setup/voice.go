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

// voiceFiles son los modelos que necesita la voz de Tuna. Con la palabra
// de activación se suma un modelo más chico y rápido para detectarla.
func voiceFiles(home string, wake bool) [][2]string {
	d := voice.Dir(home)
	files := [][2]string{
		{voice.WhisperModelURL, filepath.Join(d, voice.WhisperModelName)},
		{voice.PiperVoiceURL, filepath.Join(d, voice.PiperVoiceName)},
		{voice.PiperVoiceURL + ".json", filepath.Join(d, voice.PiperVoiceName+".json")},
	}
	if wake {
		files = append(files, [2]string{voice.WakeModelURL, filepath.Join(d, voice.WakeModelName)})
	}
	return files
}

// WakeUnitName es el servicio de systemd del usuario que escucha "Tuna".
const WakeUnitName = "cactus-tuna-listen.service"

// WakeUnit es la unidad de systemd que arranca la escucha junto con la
// sesión gráfica (Niri).
func WakeUnit(cactusBin string) string {
	return `# Generado por cactus. Se prende y apaga con: cactus tuna wake on|off
[Unit]
Description=Tuna escucha su nombre
PartOf=graphical-session.target
After=graphical-session.target pipewire.service

[Service]
ExecStart=` + cactusBin + ` tuna listen
Restart=on-failure
RestartSec=5

[Install]
WantedBy=graphical-session.target
`
}

// EnableWake escribe la unidad y la habilita (o la deshabilita).
func EnableWake(ctx context.Context, e Env, on bool) (string, error) {
	path := filepath.Join(e.ConfigDir, "systemd", "user", WakeUnitName)
	if !on {
		if _, err := os.Stat(path); err != nil {
			return "La palabra de activación ya estaba apagada", nil
		}
		if err := e.SystemctlUser(ctx, "disable", "--now", WakeUnitName); err != nil {
			return "", err
		}
		return "Tuna ya no escucha su nombre", nil
	}
	if _, err := writeFile(path, WakeUnit(e.CactusBin)); err != nil {
		return "", err
	}
	if err := e.SystemctlUser(ctx, "daemon-reload"); err != nil {
		return "", err
	}
	if err := e.SystemctlUser(ctx, "enable", "--now", WakeUnitName); err != nil {
		return "", err
	}
	return "Tuna escucha su nombre: decí \"Tuna\" y tu pedido", nil
}

// voiceStep descarga los modelos de voz que falten y prende o apaga la
// palabra de activación según lo elegido.
func voiceStep(ctx context.Context, e Env) ([]string, error) {
	wake := has(e.chosen("voice"), "wake")
	if !wake && !has(e.chosen("voice"), "on") {
		if e.SystemctlUser != nil {
			if msg, err := EnableWake(ctx, e, false); err == nil && msg != "La palabra de activación ya estaba apagada" {
				return []string{"La voz de Tuna está desactivada", msg}, nil
			}
		}
		return []string{"La voz de Tuna está desactivada"}, nil
	}
	download := e.Download
	if download == nil {
		download = httpDownload
	}
	var out []string
	for _, f := range voiceFiles(e.Home, wake) {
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
	if e.SystemctlUser != nil {
		msg, err := EnableWake(ctx, e, wake)
		if err != nil {
			return out, fmt.Errorf("palabra de activación: %w", err)
		}
		if wake || msg != "La palabra de activación ya estaba apagada" {
			out = append(out, msg)
		}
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
