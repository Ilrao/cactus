// Package tuna es la asistente de IA de cactus.
//
// Tuna recibe un pedido en texto, decide qué herramientas usar (abrir apps,
// correr comandos) y responde en pocas palabras. Funciona con Claude o con un
// modelo local en Ollama; las herramientas y el prompt son los mismos.
package tuna

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// Session es una conversación con Tuna. Cada Send agrega un turno.
type Session interface {
	Send(ctx context.Context, text string) (string, error)
	Provider() string
}

// Agent es lo que comparten los proveedores.
type Agent struct {
	System string
	Tools  []Tool
	// OnTool se llama antes de ejecutar cada herramienta, para mostrarlo.
	OnTool func(name string, input json.RawMessage)
	// LogPath es el registro de todo lo que Tuna ejecutó ("" para no guardar).
	LogPath string
	// MaxSteps limita las vueltas herramienta → modelo de un mismo pedido.
	MaxSteps int
	// Locked dice si la pantalla está bloqueada. Se consulta en cada
	// herramienta: si se bloquea a mitad de un pedido, las que cambian algo
	// se niegan aunque el modelo las pida.
	Locked func() bool
}

func (a *Agent) tool(name string) (Tool, bool) {
	for _, t := range a.Tools {
		if t.Name == name {
			return t, true
		}
	}
	return Tool{}, false
}

// run ejecuta una herramienta, la registra y devuelve el resultado como
// texto. Un error vuelve al modelo como resultado con error, no corta el
// pedido.
func (a *Agent) run(ctx context.Context, name string, input json.RawMessage) (string, bool) {
	if a.OnTool != nil {
		a.OnTool(name, input)
	}
	t, ok := a.tool(name)
	var out string
	var err error
	switch {
	case !ok:
		err = &toolError{"herramienta desconocida: " + name}
	case !t.AllowLocked && a.Locked != nil && a.Locked():
		err = &toolError{"la pantalla está bloqueada: no se puede usar " + name + " hasta que el usuario la desbloquee"}
	default:
		out, err = t.Run(ctx, input)
	}
	a.log(name, input, out, err)
	if err != nil {
		return err.Error(), true
	}
	return out, false
}

type toolError struct{ msg string }

func (e *toolError) Error() string { return e.msg }

func (a *Agent) log(name string, input json.RawMessage, out string, err error) {
	if a.LogPath == "" {
		return
	}
	if os.MkdirAll(filepath.Dir(a.LogPath), 0o700) != nil {
		return
	}
	f, ferr := os.OpenFile(a.LogPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if ferr != nil {
		return
	}
	defer f.Close()
	entry := map[string]any{"time": time.Now().Format(time.RFC3339), "tool": name, "input": input, "output": limit(out, 2000)}
	if err != nil {
		entry["error"] = err.Error()
	}
	b, _ := json.Marshal(entry)
	f.Write(append(b, '\n'))
}

func (a *Agent) maxSteps() int {
	if a.MaxSteps > 0 {
		return a.MaxSteps
	}
	return 20
}
