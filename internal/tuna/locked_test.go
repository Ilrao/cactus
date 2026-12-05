package tuna

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLockedToolsAreReadOnly(t *testing.T) {
	tools := LockedTools((&fakeSys{}).env())
	if len(tools) != 1 || tools[0].Name != "system_info" || !tools[0].AllowLocked {
		t.Fatalf("bloqueada solo puede haber system_info: %+v", tools)
	}
	for _, tl := range Tools((&fakeSys{}).env()) {
		if tl.AllowLocked && tl.Name != "system_info" {
			t.Errorf("%s cambia cosas: no puede permitirse con la pantalla bloqueada", tl.Name)
		}
	}
}

// Si la pantalla se bloquea a mitad de un pedido, las herramientas que
// cambian algo se niegan aunque el modelo las pida.
func TestAgentRefusesWhenLocked(t *testing.T) {
	f := &fakeSys{apps: testApps(t)}
	a := testAgent(t, f)
	locked := true
	a.Locked = func() bool { return locked }

	out, isErr := a.run(context.Background(), "run_command", json.RawMessage(`{"command":"rm -rf ~/Documentos"}`))
	if !isErr || !strings.Contains(out, "bloqueada") || len(f.shells) != 0 {
		t.Fatalf("run_command bloqueada: %q %v %v", out, isErr, f.shells)
	}
	if _, isErr := a.run(context.Background(), "open_app", json.RawMessage(`{"name":"firefox"}`)); !isErr || len(f.spawned) != 0 {
		t.Fatal("open_app bloqueada tiene que negarse")
	}
	if out, isErr := a.run(context.Background(), "system_info", json.RawMessage(`{"kind":"battery"}`)); isErr || out != "dato battery" {
		t.Fatalf("system_info sí se puede: %q", out)
	}
	locked = false
	if _, isErr := a.run(context.Background(), "open_app", json.RawMessage(`{"name":"firefox"}`)); isErr || len(f.spawned) != 1 {
		t.Fatal("desbloqueada tiene que funcionar")
	}
	if _, isErr := a.run(context.Background(), "system_info", json.RawMessage(`{"kind":"contraseñas"}`)); !isErr {
		t.Fatal("system_info solo acepta las consultas conocidas")
	}
}

func TestLockedMCPServer(t *testing.T) {
	a := &Agent{System: LockedPrompt(), Tools: LockedTools((&fakeSys{}).env())}
	in := `{"jsonrpc":"2.0","id":1,"method":"tools/list"}` + "\n" +
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"run_command","arguments":{"command":"ls"}}}` + "\n"
	var out strings.Builder
	a.ServeMCP(context.Background(), strings.NewReader(in), &out)
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if !strings.Contains(lines[0], `"name":"system_info"`) || strings.Contains(lines[0], "run_command") {
		t.Fatalf("herramientas: %s", lines[0])
	}
	if !strings.Contains(lines[1], `"isError":true`) {
		t.Fatalf("run_command no existe en modo bloqueado: %s", lines[1])
	}
}

func TestClaudeCodeLockedArgs(t *testing.T) {
	bin, argsFile := fakeClaude(t, `{"type":"result","subtype":"success","is_error":false,"result":"Son las 21:40.","session_id":"ses-9"}`+"\n")
	a := &Agent{System: LockedPrompt(), Tools: LockedTools((&fakeSys{}).env())}
	s := NewClaudeCodeSession(a, bin, "/usr/bin/cactus", "")
	s.Locked = true
	s.Send(context.Background(), "¿qué hora es?")
	s.Send(context.Background(), "¿y la batería?")
	raw, _ := os.ReadFile(argsFile)
	calls := strings.Split(string(raw), "===\n")
	for i, c := range calls[:2] {
		if !strings.Contains(c, `"args":["tuna","mcp","--locked"]`) {
			t.Errorf("pedido %d: el servidor MCP tiene que ir con --locked", i)
		}
		if !strings.Contains(c, "--no-session-persistence") || strings.Contains(c, "--resume") {
			t.Errorf("pedido %d: bloqueada no se guarda ni se retoma la sesión", i)
		}
		if !strings.Contains(c, "--allowedTools\n--\nmcp__cactus__system_info\n") {
			t.Errorf("pedido %d: solo system_info permitida", i)
		}
	}
}

func TestFormatTime(t *testing.T) {
	got := FormatTime(time.Date(2026, 12, 5, 21, 40, 0, 0, time.Local))
	if got != "sábado 5 de diciembre de 2026, 21:40" {
		t.Fatalf("%q", got)
	}
}

func TestBattery(t *testing.T) {
	root := t.TempDir()
	if got := batteryIn(root); !strings.Contains(got, "no tiene batería") {
		t.Fatalf("%q", got)
	}
	os.MkdirAll(filepath.Join(root, "BAT0"), 0o755)
	os.WriteFile(filepath.Join(root, "BAT0", "capacity"), []byte("82\n"), 0o644)
	os.WriteFile(filepath.Join(root, "BAT0", "status"), []byte("Discharging\n"), 0o644)
	if got := batteryIn(root); got != "Batería al 82%, descargándose." {
		t.Fatalf("%q", got)
	}
}

func TestLockedPrompt(t *testing.T) {
	p := LockedPrompt()
	for _, want := range []string{"bloqueada", "Solo respondés preguntas", "desbloquear", "conversaciones anteriores"} {
		if !strings.Contains(p, want) {
			t.Errorf("falta %q", want)
		}
	}
}
