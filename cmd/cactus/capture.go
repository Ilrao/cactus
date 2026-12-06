package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/oarpy/cactus/internal/capture"
)

const captureUsage = `uso: cactus capture [pick [photo|video]]   abre el selector de cactushell (Impr Pant)
       cactus capture record                abre el selector para grabar o detiene la grabación (Mod+Shift+R)
       cactus capture screen [--output m] [--action a]  la pantalla enfocada (Shift+Impr Pant)
       cactus capture window [--action a]   la ventana enfocada (Alt+Impr Pant)
       cactus capture shot --geometry "X,Y AxH" | --output m [--action a] [--cursor] [--json]
       cactus capture record start --geometry … | --output m [--action a] [--audio none|mic|system] [--json]
       cactus capture stop | status [--json] | windows --json
       cactus capture settings [--json] | set <clave> <valor>
       cactus capture copy|keep|edit|gif <archivo>
  --action: file (guardar), clipboard (copiar) o both (las dos); sin él, el de capture.toml`

func captureSettingsPath() string { return capture.ConfigPath(configDir()) }

func captureSettings() capture.Settings {
	return capture.Load(captureSettingsPath(), os.Getenv("HOME"))
}

// captureCmd: capturas y grabaciones de pantalla (ver internal/capture).
func captureCmd(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return capturePick(ctx, "photo")
	}
	switch args[0] {
	case "pick":
		kind := "photo"
		if len(args) > 1 {
			kind = args[1]
		}
		if kind != "photo" && kind != "video" {
			return fmt.Errorf("%s", captureUsage)
		}
		return capturePick(ctx, kind)
	case "record":
		if len(args) > 1 && args[1] == "start" {
			return captureRecord(ctx, args[2:])
		}
		if _, ok := capture.Recording(); ok {
			return capture.Stop()
		}
		return capturePick(ctx, "video")
	case "shot", "screen", "window":
		return captureShot(ctx, args[0], args[1:])
	case "stop":
		return capture.Stop()
	case "status":
		st, ok := capture.Recording()
		if len(args) > 1 && args[1] == "--json" {
			return json.NewEncoder(os.Stdout).Encode(map[string]any{"recording": ok, "state": st})
		}
		if !ok {
			fmt.Println("No se está grabando.")
			return nil
		}
		fmt.Printf("Grabando %s hace %s en %s\n", st.Target, capture.Elapsed(time.Since(st.Started)), st.File)
		return nil
	case "windows":
		ws, err := capture.Windows(ctx, capture.Exec)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(ws)
	case "settings":
		s := captureSettings()
		if len(args) > 1 && args[1] == "--json" {
			return json.NewEncoder(os.Stdout).Encode(s)
		}
		fmt.Printf("action = %s\nimage_dir = %s\nimage_format = %s\neditor = %t\nvideo_dir = %s\nvideo_format = %s\nfps = %d\naudio = %s\n",
			s.Action, s.ImageDir, s.ImageFormat, s.Editor, s.VideoDir, s.VideoFormat, s.FPS, s.Audio)
		return nil
	case "set":
		if len(args) != 3 {
			return fmt.Errorf("uso: cactus capture set <%s> <valor>", strings.Join(capture.Keys, "|"))
		}
		s := captureSettings()
		if err := s.Set(args[1], args[2], os.Getenv("HOME")); err != nil {
			return err
		}
		return capture.Save(captureSettingsPath(), s)
	case "copy", "keep", "edit", "gif":
		if len(args) != 2 {
			return fmt.Errorf("uso: cactus capture %s <archivo>", args[0])
		}
		return captureFileAction(ctx, args[0], args[1])
	}
	return fmt.Errorf("%s", captureUsage)
}

// capturePick abre el selector de la shell. Sin cactushell, una captura de
// región con slurp (y grabar no se puede: avisa).
func capturePick(ctx context.Context, kind string) error {
	if err := exec.CommandContext(ctx, "qs", "-c", "cactus", "ipc", "call", "capture", "show", kind).Run(); err == nil {
		return nil
	}
	if kind == "video" {
		return fmt.Errorf("para grabar hace falta cactushell (cactus shell)")
	}
	out, err := exec.CommandContext(ctx, "slurp", "-d").Output()
	if err != nil {
		return nil // Esc en slurp: no se captura nada.
	}
	s := captureSettings()
	r, err := capture.Shot(ctx, capture.Exec, s, capture.ShotRequest{Target: capture.Target{Geometry: strings.TrimSpace(string(out))}})
	if err != nil {
		return err
	}
	return captureDone(ctx, s, r)
}

// captureDone avisa a la shell (la tarjeta de abajo a la derecha) y, si
// está elegido, abre el editor.
func captureDone(ctx context.Context, s capture.Settings, r capture.Result) error {
	if s.Editor && r.Kind == "photo" {
		if err := exec.Command("satty", capture.EditArgs(r.File)...).Start(); err == nil {
			r.Editing = true
		}
	}
	b, _ := json.Marshal(r)
	if exec.CommandContext(ctx, "qs", "-c", "cactus", "ipc", "call", "capture", "result", string(b)).Run() != nil {
		printResult(os.Stdout, r)
	}
	return nil
}

func printResult(w io.Writer, r capture.Result) {
	what := "Captura"
	if r.Kind == "video" {
		what = "Grabación"
	}
	switch {
	case r.Saved && r.Copied:
		fmt.Fprintf(w, "%s guardada y copiada: %s\n", what, r.File)
	case r.Saved:
		fmt.Fprintf(w, "%s guardada: %s\n", what, r.File)
	default:
		fmt.Fprintf(w, "%s copiada al portapapeles\n", what)
	}
}

func captureShot(ctx context.Context, mode string, args []string) error {
	fs := flag.NewFlagSet("capture "+mode, flag.ContinueOnError)
	geometry := fs.String("geometry", "", `región "X,Y ANCHOxALTO" en coordenadas lógicas`)
	output := fs.String("output", "", "monitor entero (DP-1…)")
	action := fs.String("action", "", "file, clipboard o both")
	cursor := fs.Bool("cursor", false, "incluir el puntero")
	delay := fs.Int("delay", 0, "esperar estos segundos antes")
	asJSON := fs.Bool("json", false, "imprimir el resultado en JSON (lo usa la shell)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *delay < 0 || *delay > 60 {
		return fmt.Errorf("--delay va de 0 a 60 segundos")
	}
	t := capture.Target{Geometry: *geometry, Output: *output}
	switch mode {
	case "screen":
		if t.Output == "" {
			name, err := capture.FocusedOutput(ctx, capture.Exec)
			if err != nil {
				return err
			}
			t.Output = name
		}
		if *action == "" {
			*action = "clipboard"
		}
	case "window":
		w, err := capture.FocusedWindow(ctx, capture.Exec)
		if err != nil {
			return err
		}
		t.Geometry = w.Geometry()
	}
	time.Sleep(time.Duration(*delay) * time.Second)
	s := captureSettings()
	r, err := capture.Shot(ctx, capture.Exec, s, capture.ShotRequest{Target: t, Action: *action, Cursor: *cursor})
	if *asJSON {
		return writeEvent(os.Stdout, r, err)
	}
	if err != nil {
		return err
	}
	return captureDone(ctx, s, r)
}

// writeEvent escribe el resultado o el error como una línea JSON.
func writeEvent(w io.Writer, r capture.Result, err error) error {
	enc := json.NewEncoder(w)
	if err != nil {
		enc.Encode(map[string]string{"event": "error", "message": err.Error()})
		return err
	}
	return enc.Encode(struct {
		Event string `json:"event"`
		capture.Result
	}{"done", r})
}

// captureRecord graba hasta `cactus capture stop` (o Ctrl+C). Con --json
// escribe una línea al arrancar ({"event":"started"…}) y otra al terminar.
func captureRecord(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("capture record start", flag.ContinueOnError)
	geometry := fs.String("geometry", "", `región "X,Y ANCHOxALTO"`)
	output := fs.String("output", "", "monitor entero")
	action := fs.String("action", "", "file o both (con portapapeles se copia el archivo)")
	audio := fs.String("audio", "", "none, mic o system")
	asJSON := fs.Bool("json", false, "eventos en líneas JSON (lo usa la shell)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(stop)
	enc := json.NewEncoder(os.Stdout)
	s := captureSettings()
	r, err := capture.Record(ctx, capture.Exec, s, capture.RecordRequest{
		Target: capture.Target{Geometry: *geometry, Output: *output},
		Action: *action,
		Audio:  *audio,
		Started: func(st capture.RecordState) {
			if *asJSON {
				enc.Encode(map[string]any{"event": "started", "file": st.File, "target": st.Target, "audio": st.Audio})
			} else {
				fmt.Println("Grabando… cactus capture stop (o Ctrl+C) la termina.")
			}
		},
	}, stop)
	if *asJSON {
		return writeEvent(os.Stdout, r, err)
	}
	if err != nil {
		return err
	}
	return captureDone(ctx, s, r)
}

// captureFileAction: lo que ofrece la tarjeta después de capturar.
func captureFileAction(ctx context.Context, action, file string) error {
	if _, err := os.Stat(file); err != nil {
		return err
	}
	switch action {
	case "copy":
		return capture.Copy(ctx, file)
	case "keep":
		dst, err := capture.Keep(captureSettings(), file, time.Now())
		if err == nil {
			fmt.Println(dst)
		}
		return err
	case "edit":
		return exec.Command("satty", capture.EditArgs(file)...).Start()
	case "gif":
		out, err := capture.Gif(ctx, capture.Exec, file)
		if err == nil {
			fmt.Println(out)
		}
		return err
	}
	return nil
}
