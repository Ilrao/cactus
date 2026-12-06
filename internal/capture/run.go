package capture

import (
	"context"
	"encoding/json"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/oarpy/cactus/internal/i18n"
)

// Result es lo que queda de una captura o grabación; cactushell lo muestra
// en la tarjeta de abajo a la derecha.
type Result struct {
	Kind    string  `json:"kind"` // "photo" o "video"
	File    string  `json:"file"`
	Saved   bool    `json:"saved"`  // quedó en la carpeta elegida
	Copied  bool    `json:"copied"` // está en el portapapeles
	Width   int     `json:"width,omitempty"`
	Height  int     `json:"height,omitempty"`
	Bytes   int64   `json:"bytes"`
	Seconds float64 `json:"seconds,omitempty"`
	Editing bool    `json:"editing,omitempty"`
}

// Window es una ventana visible, con su lugar en coordenadas lógicas
// globales (las de grim -g).
type Window struct {
	ID       uint64 `json:"id"`
	Title    string `json:"title"`
	AppID    string `json:"appId"`
	Focused  bool   `json:"focused"`
	Floating bool   `json:"floating"`
	Output   string `json:"output"`
	X        int    `json:"x"`
	Y        int    `json:"y"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
}

// Geometry es la geometría de la ventana para grim o wf-recorder.
func (w Window) Geometry() string { return Geometry(w.X, w.Y, w.Width, w.Height) }

type niriOutput struct {
	Name    string `json:"name"`
	Logical *struct {
		X int `json:"x"`
		Y int `json:"y"`
	} `json:"logical"`
}

type niriWorkspace struct {
	ID       uint64 `json:"id"`
	Output   string `json:"output"`
	IsActive bool   `json:"is_active"`
}

type niriWindow struct {
	ID          uint64  `json:"id"`
	Title       *string `json:"title"`
	AppID       *string `json:"app_id"`
	WorkspaceID *uint64 `json:"workspace_id"`
	IsFocused   bool    `json:"is_focused"`
	IsFloating  bool    `json:"is_floating"`
	Layout      *struct {
		WindowSize   [2]int      `json:"window_size"`
		TilePos      *[2]float64 `json:"tile_pos_in_workspace_view"`
		WindowOffset [2]float64  `json:"window_offset_in_tile"`
	} `json:"layout"`
}

// ParseWindows arma las ventanas visibles con la salida JSON de
// `niri msg --json outputs|workspaces|windows`. La posición de cada una es
// la del monitor más tile_pos_in_workspace_view más window_offset_in_tile
// (Niri 25.08+; sin layout no se puede saber y la ventana no aparece). Van
// primero las flotantes (están arriba) y después la enfocada.
func ParseWindows(outputsJSON, workspacesJSON, windowsJSON []byte) ([]Window, error) {
	outputs := map[string]niriOutput{}
	if err := json.Unmarshal(outputsJSON, &outputs); err != nil {
		return nil, fmt.Errorf("niri outputs: %w", err)
	}
	var workspaces []niriWorkspace
	if err := json.Unmarshal(workspacesJSON, &workspaces); err != nil {
		return nil, fmt.Errorf("niri workspaces: %w", err)
	}
	var windows []niriWindow
	if err := json.Unmarshal(windowsJSON, &windows); err != nil {
		return nil, fmt.Errorf("niri windows: %w", err)
	}
	active := map[uint64]string{}
	for _, ws := range workspaces {
		if ws.IsActive {
			active[ws.ID] = ws.Output
		}
	}
	out := []Window{}
	for _, w := range windows {
		if w.WorkspaceID == nil || w.Layout == nil || w.Layout.TilePos == nil {
			continue
		}
		name, ok := active[*w.WorkspaceID]
		if !ok {
			continue
		}
		o, ok := outputs[name]
		if !ok || o.Logical == nil {
			continue
		}
		win := Window{
			ID:       w.ID,
			Focused:  w.IsFocused,
			Floating: w.IsFloating,
			Output:   name,
			X:        o.Logical.X + int(w.Layout.TilePos[0]+w.Layout.WindowOffset[0]+0.5),
			Y:        o.Logical.Y + int(w.Layout.TilePos[1]+w.Layout.WindowOffset[1]+0.5),
			Width:    w.Layout.WindowSize[0],
			Height:   w.Layout.WindowSize[1],
		}
		if w.Title != nil {
			win.Title = *w.Title
		}
		if w.AppID != nil {
			win.AppID = *w.AppID
		}
		if win.Width <= 0 || win.Height <= 0 {
			continue
		}
		out = append(out, win)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Floating != out[j].Floating {
			return out[i].Floating
		}
		return out[i].Focused && !out[j].Focused
	})
	return out, nil
}

// Runner ejecuta un comando y devuelve su salida; se reemplaza en las pruebas.
type Runner func(ctx context.Context, name string, args ...string) ([]byte, error)

// Exec ejecuta el comando de verdad.
func Exec(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return out, fmt.Errorf("%s: %s", name, msg)
	}
	return out, nil
}

// Windows pregunta a Niri las ventanas visibles.
func Windows(ctx context.Context, run Runner) ([]Window, error) {
	var parts [3][]byte
	for i, what := range []string{"outputs", "workspaces", "windows"} {
		b, err := run(ctx, "niri", "msg", "--json", what)
		if err != nil {
			return nil, err
		}
		parts[i] = b
	}
	return ParseWindows(parts[0], parts[1], parts[2])
}

// FocusedWindow es la ventana enfocada, si se ve.
func FocusedWindow(ctx context.Context, run Runner) (Window, error) {
	ws, err := Windows(ctx, run)
	if err != nil {
		return Window{}, err
	}
	for _, w := range ws {
		if w.Focused {
			return w, nil
		}
	}
	return Window{}, i18n.New("no hay ninguna ventana enfocada a la vista")
}

// FocusedOutput es el nombre del monitor enfocado.
func FocusedOutput(ctx context.Context, run Runner) (string, error) {
	b, err := run(ctx, "niri", "msg", "--json", "focused-output")
	if err != nil {
		return "", err
	}
	var o struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(b, &o); err != nil || o.Name == "" {
		return "", i18n.New("niri no dijo qué monitor está enfocado")
	}
	return o.Name, nil
}

// RuntimeDir es donde van la captura que solo se copia y el estado de la
// grabación.
func RuntimeDir() string {
	if d := os.Getenv("XDG_RUNTIME_DIR"); d != "" {
		return d
	}
	return os.TempDir()
}

// ShotRequest es una captura.
type ShotRequest struct {
	Target Target
	Action string // "" = la de Settings
	Cursor bool
	Now    time.Time
}

// Shot saca la captura, la guarda o la copia según Action y devuelve el
// resultado. Si solo se copia, el archivo queda en RuntimeDir (para la
// miniatura y para "Guardar" desde la tarjeta).
func Shot(ctx context.Context, run Runner, s Settings, req ShotRequest) (Result, error) {
	if err := req.Target.validate(); err != nil {
		return Result{}, err
	}
	action := req.Action
	if action == "" {
		action = s.Action
	}
	if !contains(Actions, action) {
		return Result{}, i18n.Errorf("destino inválido: %q (file, clipboard o both)", action)
	}
	if req.Now.IsZero() {
		req.Now = time.Now()
	}
	save := action != "clipboard"
	file := filepath.Join(RuntimeDir(), "cactus-capture."+s.ImageFormat)
	if save {
		if err := os.MkdirAll(s.ImageDir, 0o755); err != nil {
			return Result{}, err
		}
		file = filepath.Join(s.ImageDir, FileName("captura", req.Now, s.ImageFormat))
	}
	if _, err := run(ctx, "grim", ShotArgs(req.Target, file, s.ImageFormat, req.Cursor)...); err != nil {
		return Result{}, err
	}
	r := Result{Kind: "photo", File: file, Saved: save}
	if action != "file" {
		if err := CopyImage(ctx, file); err != nil {
			return r, err
		}
		r.Copied = true
	}
	r.fill()
	return r, nil
}

func (r *Result) fill() {
	if st, err := os.Stat(r.File); err == nil {
		r.Bytes = st.Size()
	}
	if r.Kind != "photo" {
		return
	}
	if f, err := os.Open(r.File); err == nil {
		if c, _, err := image.DecodeConfig(f); err == nil {
			r.Width, r.Height = c.Width, c.Height
		}
		f.Close()
	}
}

// MimeType de una imagen o video según la extensión.
func MimeType(file string) string {
	switch strings.ToLower(filepath.Ext(file)) {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".mp4":
		return "video/mp4"
	case ".webm":
		return "video/webm"
	case ".mkv":
		return "video/x-matroska"
	case ".gif":
		return "image/gif"
	}
	return "application/octet-stream"
}

// CopyImage pone una imagen en el portapapeles. wl-copy se queda atendiendo
// el portapapeles en segundo plano; no hay que esperarlo.
func CopyImage(ctx context.Context, file string) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	cmd := exec.CommandContext(ctx, "wl-copy", "--type", MimeType(file))
	cmd.Stdin = f
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("wl-copy: %s", strings.TrimSpace(string(out)+" "+err.Error()))
	}
	return nil
}

// CopyFile pone el archivo (no su contenido) en el portapapeles, como lo
// copia un gestor de archivos: sirve para pegar un video en un chat.
func CopyFile(ctx context.Context, file string) error {
	abs, err := filepath.Abs(file)
	if err != nil {
		return err
	}
	u := url.URL{Scheme: "file", Path: abs}
	cmd := exec.CommandContext(ctx, "wl-copy", "--type", "text/uri-list")
	cmd.Stdin = strings.NewReader(u.String() + "\r\n")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("wl-copy: %s", strings.TrimSpace(string(out)+" "+err.Error()))
	}
	return nil
}

// Copy copia una captura (la imagen) o una grabación (el archivo).
func Copy(ctx context.Context, file string) error {
	if strings.HasPrefix(MimeType(file), "image/") && filepath.Ext(file) != ".gif" {
		return CopyImage(ctx, file)
	}
	return CopyFile(ctx, file)
}

// Keep pasa a la carpeta de capturas una que solo se había copiado.
func Keep(s Settings, file string, now time.Time) (string, error) {
	if err := os.MkdirAll(s.ImageDir, 0o755); err != nil {
		return "", err
	}
	ext := strings.TrimPrefix(filepath.Ext(file), ".")
	dst := filepath.Join(s.ImageDir, FileName("captura", now, ext))
	if err := os.Rename(file, dst); err != nil {
		// Otra partición (/run es tmpfs): se copia y se borra.
		b, rerr := os.ReadFile(file)
		if rerr != nil {
			return "", err
		}
		if err := os.WriteFile(dst, b, 0o644); err != nil {
			return "", err
		}
		os.Remove(file)
	}
	return dst, nil
}

// EditArgs abre satty con la captura: guarda encima del mismo archivo y
// copia con wl-copy.
func EditArgs(file string) []string {
	return []string{"--filename", file, "--output-filename", file, "--copy-command", "wl-copy", "--early-exit"}
}

// GifArgs son los argumentos de ffmpeg para pasar una grabación a GIF (15
// cuadros, hasta 960 px de ancho, con paleta propia para que se vea bien).
func GifArgs(in, out string) []string {
	return []string{"-y", "-loglevel", "error", "-i", in, "-vf",
		"fps=15,scale='min(960,iw)':-2:flags=lanczos,split[a][b];[a]palettegen[p];[b][p]paletteuse", out}
}

// Gif convierte una grabación en GIF al lado del original.
func Gif(ctx context.Context, run Runner, in string) (string, error) {
	out := strings.TrimSuffix(in, filepath.Ext(in)) + ".gif"
	_, err := run(ctx, "ffmpeg", GifArgs(in, out)...)
	return out, err
}

// RecordState es la grabación en curso (en RuntimeDir/cactus-recording.json).
type RecordState struct {
	PID     int       `json:"pid"`
	File    string    `json:"file"`
	Started time.Time `json:"started"`
	Target  string    `json:"target"` // la geometría o la pantalla
	Audio   string    `json:"audio"`
}

func statePath() string { return filepath.Join(RuntimeDir(), "cactus-recording.json") }

// Recording devuelve la grabación en curso, si el proceso sigue vivo.
func Recording() (RecordState, bool) {
	var st RecordState
	b, err := os.ReadFile(statePath())
	if err != nil || json.Unmarshal(b, &st) != nil || st.PID <= 0 {
		return st, false
	}
	if syscall.Kill(st.PID, 0) != nil {
		os.Remove(statePath())
		return st, false
	}
	return st, true
}

// Stop termina la grabación en curso (wf-recorder cierra el archivo bien
// con SIGINT).
func Stop() error {
	st, ok := Recording()
	if !ok {
		return i18n.New("no se está grabando")
	}
	return syscall.Kill(st.PID, syscall.SIGINT)
}

// AudioDevice es la fuente de audio de wf-recorder según lo elegido: el
// micrófono por defecto o lo que suena (el monitor de la salida).
func AudioDevice(ctx context.Context, run Runner, audio string) string {
	switch audio {
	case "mic":
		return "default"
	case "system":
		b, err := run(ctx, "pactl", "get-default-sink")
		if sink := strings.TrimSpace(string(b)); err == nil && sink != "" {
			return sink + ".monitor"
		}
	}
	return ""
}

// RecordRequest es una grabación.
type RecordRequest struct {
	Target Target
	Action string // "" = la de Settings; con portapapeles se copia el archivo
	Audio  string // "" = la de Settings
	Now    time.Time
	// Started se llama cuando wf-recorder arrancó.
	Started func(RecordState)
}

// Record graba hasta que wf-recorder termina: Stop (o Ctrl+C) le manda
// SIGINT a este proceso y se lo pasa. Mientras tanto deja su estado en
// RuntimeDir para `cactus capture stop|status`.
func Record(ctx context.Context, run Runner, s Settings, req RecordRequest, stop <-chan os.Signal) (Result, error) {
	if err := req.Target.validate(); err != nil {
		return Result{}, err
	}
	if _, ok := Recording(); ok {
		return Result{}, i18n.New("ya se está grabando: cactus capture stop la termina")
	}
	action := req.Action
	if action == "" {
		action = s.Action
	}
	audio := req.Audio
	if audio == "" {
		audio = s.Audio
	}
	if !contains(AudioOptions, audio) {
		return Result{}, i18n.Errorf("audio inválido: %q (none, mic o system)", audio)
	}
	if req.Now.IsZero() {
		req.Now = time.Now()
	}
	if err := os.MkdirAll(s.VideoDir, 0o755); err != nil {
		return Result{}, err
	}
	file := filepath.Join(s.VideoDir, FileName("grabacion", req.Now, s.VideoFormat))
	cmd := exec.Command("wf-recorder", RecordArgs(req.Target, file, s, AudioDevice(ctx, run, audio))...)
	cmd.Stdin = nil
	cmd.Stdout = io.Discard
	var stderr strings.Builder
	cmd.Stderr = &stderr
	// Su propio grupo: un Ctrl+C en la terminal no le llega dos veces.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return Result{}, fmt.Errorf("wf-recorder: %w", err)
	}
	target := req.Target.Geometry
	if target == "" {
		target = req.Target.Output
	}
	st := RecordState{PID: os.Getpid(), File: file, Started: time.Now(), Target: target, Audio: audio}
	if b, err := json.Marshal(st); err == nil {
		os.WriteFile(statePath(), b, 0o600)
	}
	defer os.Remove(statePath())
	if req.Started != nil {
		req.Started(st)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	var err error
	select {
	case err = <-done:
	case <-stop:
		cmd.Process.Signal(syscall.SIGINT)
		select {
		case err = <-done:
		case <-time.After(10 * time.Second):
			cmd.Process.Kill()
			err = <-done
		}
	}
	r := Result{Kind: "video", File: file, Saved: true, Seconds: time.Since(st.Started).Seconds()}
	if _, serr := os.Stat(file); serr != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" && err != nil {
			msg = err.Error()
		}
		return r, i18n.Errorf("wf-recorder no grabó nada: %s", lastLine(msg))
	}
	r.fill()
	if action != "file" {
		if cerr := CopyFile(ctx, file); cerr == nil {
			r.Copied = true
		}
	}
	return r, nil
}

func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// Elapsed es el tiempo de grabación en "MM:SS".
func Elapsed(d time.Duration) string {
	s := int(d.Seconds())
	return fmt.Sprintf("%02d:%02d", s/60, s%60)
}

// ParseSeconds lee una espera en segundos (0 a 60).
func ParseSeconds(v string) (int, error) {
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 || n > 60 {
		return 0, i18n.Errorf("espera inválida: %q (de 0 a 60 segundos)", v)
	}
	return n, nil
}
