package capture

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestDefaultsUseUserDirs(t *testing.T) {
	home := t.TempDir()
	os.MkdirAll(filepath.Join(home, ".config"), 0o755)
	os.WriteFile(filepath.Join(home, ".config", "user-dirs.dirs"), []byte("# xdg\nXDG_PICTURES_DIR=\"$HOME/Imágenes\"\nXDG_VIDEOS_DIR=\"$HOME\"\n"), 0o644)
	s := Defaults(home)
	if s.ImageDir != filepath.Join(home, "Imágenes", "Capturas") {
		t.Errorf("imágenes: %s", s.ImageDir)
	}
	// XDG_VIDEOS_DIR = $HOME es "sin carpeta": va la de siempre.
	if s.VideoDir != filepath.Join(home, "Videos", "Grabaciones") {
		t.Errorf("videos: %s", s.VideoDir)
	}
	if s.Action != "both" || s.ImageFormat != "png" || s.FPS != 60 || s.Audio != "mic" {
		t.Errorf("por defecto: %+v", s)
	}
}

func TestSaveLoadAndSet(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, ".config", "cactus", "capture.toml")
	s := Defaults(home)
	for _, kv := range [][2]string{{"action", "clipboard"}, {"image_format", "jpeg"}, {"editor", "true"}, {"video_format", "webm"}, {"fps", "30"}, {"audio", "system"}, {"image_dir", "~/Capturas"}} {
		if err := s.Set(kv[0], kv[1], home); err != nil {
			t.Fatal(err)
		}
	}
	for _, kv := range [][2]string{{"action", "nube"}, {"fps", "24"}, {"editor", "sí"}, {"image_dir", "relativa"}, {"clave", "x"}} {
		if err := s.Set(kv[0], kv[1], home); err == nil {
			t.Errorf("%s = %s tendría que fallar", kv[0], kv[1])
		}
	}
	if err := Save(path, s); err != nil {
		t.Fatal(err)
	}
	got := Load(path, home)
	if !reflect.DeepEqual(got, s) {
		t.Errorf("leído %+v, guardado %+v", got, s)
	}
	if got.ImageFormat != "jpg" || got.ImageDir != filepath.Join(home, "Capturas") {
		t.Errorf("%+v", got)
	}
	// Un archivo con valores que no van se lee con los de siempre.
	os.WriteFile(path, []byte("action = \"x\"\nfps = 1000\n"), 0o644)
	if d := Load(path, home); d.Action != "both" || d.FPS != 60 {
		t.Errorf("valores inválidos: %+v", d)
	}
}

func TestShotArgs(t *testing.T) {
	got := ShotArgs(Target{Geometry: "10,20 300x200"}, "/tmp/a.png", "png", true)
	want := []string{"-t", "png", "-c", "-g", "10,20 300x200", "/tmp/a.png"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("región: %q", got)
	}
	got = ShotArgs(Target{Output: "DP-1"}, "/tmp/a.jpg", "jpg", false)
	want = []string{"-t", "jpeg", "-q", "92", "-o", "DP-1", "/tmp/a.jpg"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("pantalla: %q", got)
	}
}

func TestRecordArgs(t *testing.T) {
	s := Settings{VideoFormat: "mp4", FPS: 60}
	got := RecordArgs(Target{Geometry: "0,0 640x480"}, "/v/a.mp4", s, "default")
	want := []string{"-y", "-f", "/v/a.mp4", "-r", "60", "-g", "0,0 640x480", "--audio"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("mp4: %q", got)
	}
	s.VideoFormat, s.FPS = "webm", 30
	got = RecordArgs(Target{Output: "HDMI-A-1"}, "/v/a.webm", s, "alsa_output.pci.monitor")
	want = []string{"-y", "-f", "/v/a.webm", "-r", "30", "-o", "HDMI-A-1", "-c", "libvpx-vp9", "-C", "libopus", "--audio=alsa_output.pci.monitor"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("webm: %q", got)
	}
	got = RecordArgs(Target{Output: "DP-1"}, "/v/a.mkv", Settings{VideoFormat: "mkv", FPS: 60}, "")
	if strings.Contains(strings.Join(got, " "), "audio") {
		t.Errorf("sin audio: %q", got)
	}
}

func TestTargetValidate(t *testing.T) {
	for _, bad := range []Target{{}, {Geometry: "a,b cxd"}, {Geometry: "0,0 0x10"}, {Geometry: "0,0 1x1", Output: "DP-1"}, {Output: "DP 1"}} {
		if bad.validate() == nil {
			t.Errorf("%+v tendría que fallar", bad)
		}
	}
	for _, ok := range []Target{{Geometry: "-1920,0 100x50"}, {Output: "eDP-1"}} {
		if err := ok.validate(); err != nil {
			t.Errorf("%+v: %v", ok, err)
		}
	}
}

func TestFileName(t *testing.T) {
	now := time.Date(2026, 12, 6, 12, 4, 31, 0, time.Local)
	if got := FileName("captura", now, "png"); got != "captura-2026-12-06-12-04-31.png" {
		t.Error(got)
	}
}

// La salida real de Niri 26.04 (recortada): dos monitores, una ventana en
// mosaico, una flotante, una en un escritorio que no se ve y una sin
// lugar todavía.
const (
	niriOutputs    = `{"DP-1":{"name":"DP-1","logical":{"x":0,"y":0,"width":2560,"height":1440,"scale":1.0,"transform":"Normal"}},"HDMI-A-1":{"name":"HDMI-A-1","logical":{"x":2560,"y":0,"width":1920,"height":1080,"scale":1.0,"transform":"Normal"}},"eDP-1":{"name":"eDP-1","logical":null}}`
	niriWorkspaces = `[{"id":1,"idx":1,"name":null,"output":"DP-1","is_urgent":false,"is_active":true,"is_focused":true,"active_window_id":10},{"id":2,"idx":2,"name":null,"output":"DP-1","is_active":false},{"id":3,"idx":1,"name":null,"output":"HDMI-A-1","is_active":true}]`
	niriWindows    = `[
	 {"id":10,"title":"ghostty","app_id":"com.mitchellh.ghostty","pid":1,"workspace_id":1,"is_focused":true,"is_floating":false,"is_urgent":false,"layout":{"pos_in_scrolling_layout":[1,1],"tile_size":[1264.0,1384.0],"window_size":[1256,1376],"tile_pos_in_workspace_view":[16.0,52.0],"window_offset_in_tile":[4.0,4.0]}},
	 {"id":11,"title":"Zen","app_id":"zen","workspace_id":2,"is_focused":false,"is_floating":false,"layout":{"tile_size":[1,1],"window_size":[800,600],"tile_pos_in_workspace_view":[0.0,0.0],"window_offset_in_tile":[0.0,0.0]}},
	 {"id":12,"title":"Calculadora","app_id":null,"workspace_id":3,"is_focused":false,"is_floating":true,"layout":{"pos_in_scrolling_layout":null,"tile_size":[400,500],"window_size":[400,500],"tile_pos_in_workspace_view":[100.5,200.0],"window_offset_in_tile":[0.0,0.0]}},
	 {"id":13,"title":"nueva","app_id":"x","workspace_id":1,"is_focused":false,"is_floating":false,"layout":{"tile_size":[1,1],"window_size":[10,10],"tile_pos_in_workspace_view":null,"window_offset_in_tile":[0,0]}}
	]`
)

func TestParseWindows(t *testing.T) {
	ws, err := ParseWindows([]byte(niriOutputs), []byte(niriWorkspaces), []byte(niriWindows))
	if err != nil {
		t.Fatal(err)
	}
	if len(ws) != 2 {
		t.Fatalf("ventanas visibles: %+v", ws)
	}
	if ws[0].ID != 12 || ws[0].Geometry() != "2661,200 400x500" || ws[0].Output != "HDMI-A-1" {
		t.Errorf("la flotante va primero, corrida al segundo monitor: %+v", ws[0])
	}
	if ws[1].ID != 10 || ws[1].Geometry() != "20,56 1256x1376" || !ws[1].Focused || ws[1].Title != "ghostty" {
		t.Errorf("en mosaico: %+v", ws[1])
	}
	run := func(_ context.Context, name string, args ...string) ([]byte, error) {
		switch args[len(args)-1] {
		case "outputs":
			return []byte(niriOutputs), nil
		case "workspaces":
			return []byte(niriWorkspaces), nil
		case "windows":
			return []byte(niriWindows), nil
		case "focused-output":
			return []byte(`{"name":"HDMI-A-1"}`), nil
		}
		return nil, nil
	}
	w, err := FocusedWindow(context.Background(), run)
	if err != nil || w.ID != 10 {
		t.Errorf("enfocada: %+v %v", w, err)
	}
	if o, err := FocusedOutput(context.Background(), run); err != nil || o != "HDMI-A-1" {
		t.Errorf("monitor: %q %v", o, err)
	}
}

func TestShotSavesAndRunsGrim(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	s := Defaults(home)
	var got []string
	run := func(_ context.Context, name string, args ...string) ([]byte, error) {
		got = append([]string{name}, args...)
		return nil, os.WriteFile(args[len(args)-1], []byte("x"), 0o644)
	}
	now := time.Date(2026, 12, 6, 12, 4, 31, 0, time.Local)
	r, err := Shot(context.Background(), run, s, ShotRequest{Target: Target{Output: "DP-1"}, Action: "file", Now: now})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(s.ImageDir, "captura-2026-12-06-12-04-31.png")
	if r.File != want || !r.Saved || r.Copied || r.Bytes != 1 || r.Kind != "photo" {
		t.Errorf("%+v", r)
	}
	if got[0] != "grim" || got[len(got)-1] != want {
		t.Errorf("grim: %q", got)
	}
	if _, err := Shot(context.Background(), run, s, ShotRequest{Target: Target{Output: "DP-1"}, Action: "nube"}); err == nil {
		t.Error("un destino inválido tendría que fallar")
	}
}

func TestKeepMovesToFolder(t *testing.T) {
	home := t.TempDir()
	s := Defaults(home)
	tmp := filepath.Join(t.TempDir(), "cactus-capture.png")
	os.WriteFile(tmp, []byte("png"), 0o644)
	dst, err := Keep(s, tmp, time.Date(2026, 1, 2, 3, 4, 5, 0, time.Local))
	if err != nil {
		t.Fatal(err)
	}
	if dst != filepath.Join(s.ImageDir, "captura-2026-01-02-03-04-05.png") {
		t.Error(dst)
	}
	if _, err := os.Stat(tmp); !os.IsNotExist(err) {
		t.Error("tendría que moverse, no copiarse")
	}
}

func TestMimeAndGif(t *testing.T) {
	for f, m := range map[string]string{"a.PNG": "image/png", "a.jpg": "image/jpeg", "a.mkv": "video/x-matroska", "a.webm": "video/webm"} {
		if MimeType(f) != m {
			t.Errorf("%s: %s", f, MimeType(f))
		}
	}
	args := GifArgs("/v/a.mp4", "/v/a.gif")
	if args[len(args)-1] != "/v/a.gif" || !strings.Contains(strings.Join(args, " "), "palettegen") {
		t.Errorf("%q", args)
	}
	if Elapsed(83*time.Second) != "01:23" {
		t.Error(Elapsed(83 * time.Second))
	}
}

func TestAudioDevice(t *testing.T) {
	run := func(_ context.Context, name string, args ...string) ([]byte, error) {
		return []byte("alsa_output.pci-0000_00_1f.3.analog-stereo\n"), nil
	}
	ctx := context.Background()
	if d := AudioDevice(ctx, run, "system"); d != "alsa_output.pci-0000_00_1f.3.analog-stereo.monitor" {
		t.Error(d)
	}
	if AudioDevice(ctx, run, "mic") != "default" || AudioDevice(ctx, run, "none") != "" {
		t.Error("mic / none")
	}
}
