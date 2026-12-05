// Package tuna es el agente de IA de cactus.
//
// Tuna recibe pedidos en texto o voz y los resuelve llamando herramientas
// del sistema. Puede usar un modelo local o un proveedor externo.
package tuna

import "context"

// Provider es un backend de modelo de lenguaje.
type Provider interface {
	Name() string
	Complete(ctx context.Context, prompt string, tools []Tool) (Response, error)
}

// Tool es una acción que Tuna puede ejecutar, como abrir una app.
type Tool struct {
	Name        string
	Description string
	// Privileged marca las acciones que necesitan root: se ejecutan con
	// pkexec y antes se crea un snapshot del sistema.
	Privileged bool
}

// Response es la respuesta del modelo: texto para decir o mostrar, y
// llamadas a herramientas para ejecutar.
type Response struct {
	Text      string
	ToolCalls []ToolCall
}

// ToolCall es un pedido del modelo para ejecutar una herramienta.
type ToolCall struct {
	Tool string
	Args map[string]string
}
