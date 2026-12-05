package tuna

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
)

// ServeMCP atiende el protocolo MCP por stdin/stdout (JSON-RPC 2.0, un
// mensaje por línea). Así Claude Code usa las herramientas de Tuna con el
// mismo registro y las mismas reglas (pkexec, nada de sudo).
func (a *Agent) ServeMCP(ctx context.Context, in io.Reader, out io.Writer) error {
	type request struct {
		JSONRPC string          `json:"jsonrpc"`
		ID      json.RawMessage `json:"id,omitempty"`
		Method  string          `json:"method"`
		Params  json.RawMessage `json:"params,omitempty"`
	}
	enc := json.NewEncoder(out)
	reply := func(id json.RawMessage, result any) error {
		return enc.Encode(map[string]any{"jsonrpc": "2.0", "id": id, "result": result})
	}
	fail := func(id json.RawMessage, code int, msg string) error {
		return enc.Encode(map[string]any{"jsonrpc": "2.0", "id": id, "error": map[string]any{"code": code, "message": msg}})
	}

	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	for sc.Scan() {
		var req request
		if err := json.Unmarshal(sc.Bytes(), &req); err != nil {
			if err := fail(json.RawMessage("null"), -32700, "JSON inválido"); err != nil {
				return err
			}
			continue
		}
		if len(req.ID) == 0 {
			continue // notificación (por ejemplo notifications/initialized)
		}
		var err error
		switch req.Method {
		case "initialize":
			var p struct {
				ProtocolVersion string `json:"protocolVersion"`
			}
			_ = json.Unmarshal(req.Params, &p)
			if p.ProtocolVersion == "" {
				p.ProtocolVersion = "2025-06-18"
			}
			err = reply(req.ID, map[string]any{
				"protocolVersion": p.ProtocolVersion,
				"capabilities":    map[string]any{"tools": map[string]any{}},
				"serverInfo":      map[string]any{"name": "cactus", "version": "1"},
			})
		case "ping":
			err = reply(req.ID, map[string]any{})
		case "tools/list":
			var tools []map[string]any
			for _, t := range a.Tools {
				tools = append(tools, map[string]any{
					"name":        t.Name,
					"description": t.Description,
					"inputSchema": map[string]any{"type": "object", "properties": t.Properties, "required": t.Required},
				})
			}
			err = reply(req.ID, map[string]any{"tools": tools})
		case "tools/call":
			var p struct {
				Name      string          `json:"name"`
				Arguments json.RawMessage `json:"arguments"`
			}
			if e := json.Unmarshal(req.Params, &p); e != nil {
				err = fail(req.ID, -32602, "parámetros inválidos")
				break
			}
			if len(p.Arguments) == 0 {
				p.Arguments = json.RawMessage("{}")
			}
			text, isErr := a.run(ctx, p.Name, p.Arguments)
			err = reply(req.ID, map[string]any{
				"content": []map[string]any{{"type": "text", "text": text}},
				"isError": isErr,
			})
		default:
			err = fail(req.ID, -32601, "método desconocido: "+req.Method)
		}
		if err != nil {
			return err
		}
	}
	return sc.Err()
}
