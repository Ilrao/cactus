package tuna

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

func writeDesktop(t *testing.T, dir, id, body string) {
	t.Helper()
	os.MkdirAll(dir, 0o755)
	if err := os.WriteFile(filepath.Join(dir, id+".desktop"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func testApps(t *testing.T) []App {
	user, sys := t.TempDir(), t.TempDir()
	writeDesktop(t, sys, "android-studio", "[Desktop Entry]\nType=Application\nName=Android Studio\nExec=/opt/android-studio/bin/studio %f\n")
	writeDesktop(t, user, "android-studio", "[Desktop Entry]\nType=Application\nName=Android Studio\nExec=env _JAVA_OPTIONS=-Dawt.toolkit.name=WLToolkit /opt/android-studio/bin/studio %f\n")
	writeDesktop(t, sys, "firefox", "[Desktop Entry]\nType=Application\nName=Firefox\nGenericName=Navegador web\nKeywords=web;browser;internet;\nExec=firefox %u\n")
	writeDesktop(t, sys, "org.gnome.Nautilus", "[Desktop Entry]\nType=Application\nName=Archivos\nKeywords=folder;files;\nExec=nautilus --new-window %U\n")
	writeDesktop(t, sys, "oculta", "[Desktop Entry]\nType=Application\nName=Oculta\nNoDisplay=true\nExec=oculta\n")
	writeDesktop(t, sys, "htop", "[Desktop Entry]\nType=Application\nName=htop\nTerminal=true\nExec=htop\n")
	writeDesktop(t, sys, "gimp", "[Desktop Entry]\nType=Application\nName=GIMP\nExec=gimp %U\n[Desktop Action new]\nName=Nueva ventana\nExec=gimp --new\n")
	return LoadApps([]string{user, sys})
}

func TestLoadApps(t *testing.T) {
	apps := testApps(t)
	byID := map[string]App{}
	for _, a := range apps {
		byID[a.ID] = a
	}
	if _, ok := byID["oculta"]; ok {
		t.Error("NoDisplay no debería aparecer")
	}
	if got := byID["android-studio"].Exec; got[0] != "env" {
		t.Errorf("el .desktop del usuario tiene que ganar: %v", got)
	}
	if got := byID["gimp"].Exec; !slices.Equal(got, []string{"gimp"}) {
		t.Errorf("Exec de gimp: %v (no tiene que leer las acciones)", got)
	}
}

func TestExecArgs(t *testing.T) {
	got := execArgs(`sh -c "echo hola %%; ls" %F --flag=%u`)
	want := []string{"sh", "-c", "echo hola %; ls", "--flag=%u"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q", got)
	}
}

func TestFindApps(t *testing.T) {
	apps := testApps(t)
	for q, want := range map[string]string{
		"android studio": "Android Studio",
		"Android-Studio": "Android Studio",
		"firefox":        "Firefox",
		"navegador":      "Firefox",
		"files":          "Archivos",
		"nautilus":       "Archivos",
	} {
		got := FindApps(apps, q)
		if len(got) == 0 || got[0].Name != want {
			t.Errorf("%q → %v", q, got)
		}
	}
	if len(FindApps(apps, "photoshop")) != 0 {
		t.Error("no debería encontrar photoshop")
	}
}

type fakeSys struct {
	apps    []App
	spawned [][]string
	shells  []string
	root    []bool
}

func (f *fakeSys) env() Env {
	return Env{
		Apps:  func() []App { return f.apps },
		Spawn: func(a []string) error { f.spawned = append(f.spawned, a); return nil },
		Shell: func(_ context.Context, c string, r bool) (string, int, error) {
			f.shells = append(f.shells, c)
			f.root = append(f.root, r)
			return "ok", 0, nil
		},
	}
}

func runTool(t *testing.T, tools []Tool, name, input string) (string, error) {
	t.Helper()
	for _, tl := range tools {
		if tl.Name == name {
			return tl.Run(context.Background(), json.RawMessage(input))
		}
	}
	t.Fatalf("no existe %s", name)
	return "", nil
}

func TestOpenAppTool(t *testing.T) {
	f := &fakeSys{apps: testApps(t)}
	tools := Tools(f.env())
	out, err := runTool(t, tools, "open_app", `{"name":"android studio"}`)
	if err != nil || !strings.Contains(out, "Android Studio") {
		t.Fatalf("%q %v", out, err)
	}
	if len(f.spawned) != 1 || f.spawned[0][0] != "env" {
		t.Fatalf("spawn: %v", f.spawned)
	}
	if _, err := runTool(t, tools, "open_app", `{"name":"htop"}`); err == nil {
		t.Fatal("las apps de terminal no se abren con open_app")
	}
	if _, err := runTool(t, tools, "open_app", `{"name":"photoshop"}`); err == nil {
		t.Fatal("una app que no existe es un error")
	}
}

func TestRunCommandTool(t *testing.T) {
	f := &fakeSys{}
	tools := Tools(f.env())
	if _, err := runTool(t, tools, "run_command", `{"command":"sudo pacman -S foo"}`); err == nil {
		t.Fatal("sudo tiene que rechazarse")
	}
	out, err := runTool(t, tools, "run_command", `{"command":"pacman -S foo","as_root":true}`)
	if err != nil || !strings.Contains(out, "código de salida: 0") {
		t.Fatalf("%q %v", out, err)
	}
	if !f.root[0] {
		t.Fatal("as_root no llegó")
	}
}

func TestSystemShell(t *testing.T) {
	env := SystemEnv(t.TempDir())
	out, code, err := env.Shell(context.Background(), "echo hola; exit 3", false)
	if err != nil || code != 3 || strings.TrimSpace(out) != "hola" {
		t.Fatalf("%q %d %v", out, code, err)
	}
}

func testAgent(t *testing.T, f *fakeSys) *Agent {
	return &Agent{System: SystemPrompt(Context{Terminal: "ghostty"}), Tools: Tools(f.env()), LogPath: filepath.Join(t.TempDir(), "tuna.log")}
}

// Ollama: el modelo pide abrir una app y después responde.
func TestOllamaLoop(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Model    string          `json:"model"`
			Messages []ollamaMessage `json:"messages"`
			Tools    []any           `json:"tools"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		calls++
		if calls == 1 {
			if req.Messages[0].Role != "system" || len(req.Tools) != 2 {
				t.Errorf("primer pedido: %+v", req)
			}
			io.WriteString(w, `{"message":{"role":"assistant","content":"","tool_calls":[{"function":{"name":"open_app","arguments":{"name":"android studio"}}}]}}`)
			return
		}
		last := req.Messages[len(req.Messages)-1]
		if last.Role != "tool" || !strings.Contains(last.Content, "Abrí Android Studio") {
			t.Errorf("resultado de la herramienta: %+v", last)
		}
		io.WriteString(w, `{"message":{"role":"assistant","content":"<think>listo</think>\nDale, ahí te lo abrí."}}`)
	}))
	defer srv.Close()

	f := &fakeSys{apps: testApps(t)}
	a := testAgent(t, f)
	s := NewOllamaSession(a, srv.URL, "qwen3:8b")
	reply, err := s.Send(context.Background(), "Che, abrime Android Studio")
	if err != nil || reply != "Dale, ahí te lo abrí." {
		t.Fatalf("%q %v", reply, err)
	}
	if len(f.spawned) != 1 {
		t.Fatal("no abrió la app")
	}
	log, _ := os.ReadFile(a.LogPath)
	if !strings.Contains(string(log), `"tool":"open_app"`) {
		t.Fatalf("registro: %s", log)
	}
}

// Claude: verifica el pedido (modelo, fallbacks, herramientas) y el ida y
// vuelta del tool_use.
func TestClaudeLoop(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		body, _ := io.ReadAll(r.Body)
		var req map[string]any
		json.Unmarshal(body, &req)
		if calls == 1 {
			if req["model"] != DefaultClaudeModel || req["fallbacks"] != "default" {
				t.Errorf("pedido: model=%v fallbacks=%v", req["model"], req["fallbacks"])
			}
			if !strings.Contains(r.Header.Get("anthropic-beta"), "server-side-fallback-2026-07-01") {
				t.Errorf("falta el beta de fallbacks: %q", r.Header.Get("anthropic-beta"))
			}
			if oc, _ := req["output_config"].(map[string]any); oc["effort"] != "low" {
				t.Errorf("effort: %v", req["output_config"])
			}
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{"id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5-5","stop_reason":"tool_use",
				"content":[{"type":"tool_use","id":"tu_1","name":"run_command","input":{"command":"wpctl set-volume @DEFAULT_AUDIO_SINK@ 30%"}}],
				"usage":{"input_tokens":10,"output_tokens":5}}`)
			return
		}
		msgs := req["messages"].([]any)
		last := msgs[len(msgs)-1].(map[string]any)
		content := last["content"].([]any)[0].(map[string]any)
		if content["type"] != "tool_result" || content["tool_use_id"] != "tu_1" {
			t.Errorf("resultado: %v", content)
		}
		if len(msgs) != 3 {
			t.Errorf("el historial tiene que tener 3 mensajes, tiene %d", len(msgs))
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"id":"msg_2","type":"message","role":"assistant","model":"claude-opus-5-5","stop_reason":"end_turn",
			"content":[{"type":"text","text":"Listo, bajé el volumen al 30%."}],"usage":{"input_tokens":10,"output_tokens":5}}`)
	}))
	defer srv.Close()

	f := &fakeSys{}
	s := NewClaudeSession(testAgent(t, f), "", "low", option.WithBaseURL(srv.URL), option.WithAPIKey("test"))
	reply, err := s.Send(context.Background(), "bajá el volumen al 30")
	if err != nil || reply != "Listo, bajé el volumen al 30%." {
		t.Fatalf("%q %v", reply, err)
	}
	if len(f.shells) != 1 || !strings.Contains(f.shells[0], "wpctl") {
		t.Fatalf("comandos: %v", f.shells)
	}
}

func TestConfig(t *testing.T) {
	p := filepath.Join(t.TempDir(), "tuna.toml")
	os.WriteFile(p, []byte(DefaultConfigFile("ollama")), 0o644)
	c := LoadConfig(p)
	if c.Provider != "ollama" || c.ClaudeModel != DefaultClaudeModel || c.Effort != "low" || c.OllamaModel != DefaultOllamaModel {
		t.Fatalf("%+v", c)
	}
	if LoadConfig(filepath.Join(t.TempDir(), "no")).Provider != "auto" {
		t.Fatal("por defecto auto")
	}
}

func TestSystemPromptRules(t *testing.T) {
	p := SystemPrompt(Context{Distro: "CachyOS"})
	for _, want := range []string{"Tuna", "Wayland", "Nunca uses sudo", "as_root", "CachyOS"} {
		if !strings.Contains(p, want) {
			t.Errorf("falta %q", want)
		}
	}
}
