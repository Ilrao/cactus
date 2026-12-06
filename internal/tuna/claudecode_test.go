package tuna

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestServeMCP(t *testing.T) {
	f := &fakeSys{apps: testApps(t)}
	a := testAgent(t, f)
	in := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"claude-code","version":"1"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"open_app","arguments":{"name":"firefox"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"run_command","arguments":{"command":"sudo rm -rf /"}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"nada"}`,
	}, "\n") + "\n"
	var out bytes.Buffer
	if err := a.ServeMCP(context.Background(), strings.NewReader(in), &out); err != nil {
		t.Fatal(err)
	}
	var resps []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		var r map[string]any
		if err := json.Unmarshal([]byte(l), &r); err != nil {
			t.Fatalf("respuesta no es JSON: %s", l)
		}
		resps = append(resps, r)
	}
	if len(resps) != 5 {
		t.Fatalf("se esperaban 5 respuestas (la notificación no responde), hay %d", len(resps))
	}
	init := resps[0]["result"].(map[string]any)
	if init["protocolVersion"] != "2025-06-18" {
		t.Errorf("initialize: %v", init)
	}
	if tools := resps[1]["result"].(map[string]any)["tools"].([]any); len(tools) != 4 {
		t.Errorf("tools/list: %v", tools)
	}
	call := resps[2]["result"].(map[string]any)
	if call["isError"] != false || !strings.Contains(call["content"].([]any)[0].(map[string]any)["text"].(string), "Firefox") {
		t.Errorf("open_app: %v", call)
	}
	if len(f.spawned) != 1 {
		t.Error("no abrió la app")
	}
	if resps[3]["result"].(map[string]any)["isError"] != true || len(f.shells) != 0 {
		t.Error("sudo tiene que rechazarse también por MCP")
	}
	if resps[4]["error"] == nil {
		t.Error("un método desconocido es un error")
	}
}

// fakeClaude crea un "claude" que guarda sus argumentos y responde lo que
// se le indique.
func fakeClaude(t *testing.T, output string) (bin, argsFile string) {
	t.Helper()
	dir := t.TempDir()
	argsFile = filepath.Join(dir, "args")
	outFile := filepath.Join(dir, "out")
	os.WriteFile(outFile, []byte(output), 0o644)
	script := "#!/bin/sh\nfor a in \"$@\"; do printf '%s\\n--\\n' \"$a\" >> " + argsFile + "; done\necho === >> " + argsFile + "\ncat " + outFile + "\n"
	bin = filepath.Join(dir, "claude")
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin, argsFile
}

func TestClaudeCodeSession(t *testing.T) {
	bin, argsFile := fakeClaude(t, strings.Join([]string{
		`{"type":"system","subtype":"init","session_id":"ses-1"}`,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"mcp__cactus__open_app","input":{"name":"android studio"}}]},"session_id":"ses-1"}`,
		`{"type":"result","subtype":"success","is_error":false,"result":"Dale, ahí te lo abrí.","session_id":"ses-1"}`,
	}, "\n")+"\n")
	a := testAgent(t, &fakeSys{})
	var tools []string
	s := NewClaudeCodeSession(a, bin, "/usr/bin/cactus", "")
	s.OnTool = func(name string, _ json.RawMessage) { tools = append(tools, name) }

	reply, err := s.Send(context.Background(), "che, abrime android studio")
	if err != nil || reply != "Dale, ahí te lo abrí." {
		t.Fatalf("%q %v", reply, err)
	}
	if len(tools) != 1 || tools[0] != "open_app" {
		t.Fatalf("herramientas mostradas: %v", tools)
	}
	if _, err := s.Send(context.Background(), "gracias"); err != nil {
		t.Fatal(err)
	}

	raw, _ := os.ReadFile(argsFile)
	calls := strings.Split(string(raw), "===\n")
	first := strings.Split(calls[0], "\n--\n")
	has := func(args []string, flag, value string) bool {
		for i, a := range args {
			if a == flag && (value == "*" || (i+1 < len(args) && args[i+1] == value)) {
				return true
			}
		}
		return false
	}
	for _, c := range [][2]string{
		{"-p", "che, abrime android studio"},
		{"--tools", ""},
		{"--strict-mcp-config", "*"},
		{"--allowedTools", "mcp__cactus__open_app,mcp__cactus__run_command,mcp__cactus__system_info,mcp__cactus__media_control"},
		{"--output-format", "stream-json"},
	} {
		if !has(first, c[0], c[1]) {
			t.Errorf("falta %s %q en %q", c[0], c[1], first)
		}
	}
	if !strings.Contains(calls[0], `"command":"/usr/bin/cactus"`) || !strings.Contains(calls[0], `"args":["tuna","mcp"]`) {
		t.Error("el servidor MCP tiene que ser cactus tuna mcp")
	}
	if has(first, "--resume", "*") {
		t.Error("el primer pedido no retoma sesión")
	}
	if second := strings.Split(calls[1], "\n--\n"); !has(second, "--resume", "ses-1") {
		t.Errorf("el segundo pedido tiene que retomar la sesión: %q", second)
	}
}

func TestClaudeCodeNotLoggedIn(t *testing.T) {
	bin, _ := fakeClaude(t, `{"type":"result","subtype":"success","is_error":true,"result":"Not logged in · Please run /login","session_id":"x"}`+"\n")
	s := NewClaudeCodeSession(testAgent(t, &fakeSys{}), bin, "cactus", "")
	if _, err := s.Send(context.Background(), "hola"); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("sin sesión tiene que ser ErrUnavailable: %v", err)
	}
}

func TestClaudeCodeMissing(t *testing.T) {
	s := NewClaudeCodeSession(testAgent(t, &fakeSys{}), filepath.Join(t.TempDir(), "no-existe"), "cactus", "")
	if _, err := s.Send(context.Background(), "hola"); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("sin Claude Code tiene que ser ErrUnavailable: %v", err)
	}
}

// Con Engram, Tuna suma la memoria; con la pantalla bloqueada, nunca.
func TestClaudeCodeMemory(t *testing.T) {
	a := &Agent{System: "sos Tuna", Tools: []Tool{{Name: "open_app"}}}
	for _, locked := range []bool{false, true} {
		s := NewClaudeCodeSession(a, "claude", "/usr/bin/cactus", "")
		s.Memory = "/usr/bin/engram"
		s.Locked = locked
		joined := strings.Join(s.args("hola"), "\n")
		has := strings.Contains(joined, "/usr/bin/engram") && strings.Contains(joined, "mcp__cactus__open_app,mcp__engram") && strings.Contains(joined, "mem_search")
		if has == locked {
			t.Errorf("locked=%v: memoria %v\n%s", locked, has, joined)
		}
	}
	if toolName("mcp__engram__mem_save") != "memory:mem_save" || toolName("mcp__cactus__open_app") != "open_app" {
		t.Error("toolName")
	}
}
