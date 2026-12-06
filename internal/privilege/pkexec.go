// Package privilege ejecuta acciones que necesitan root.
//
// Regla del proyecto: nunca se usa sudo. Todo pasa por pkexec, que muestra
// el diálogo de polkit o, si hay una terminal, pkttyagent (ver ttyAgent).
package privilege

import (
	"context"
	"io"
	"os"
	"os/exec"

	"github.com/oarpy/cactus/internal/i18n"
)

// HelperPath es el binario privilegiado que declara la política
// data/polkit/org.cactus.policy. Las acciones comunes pasan por él para que
// el diálogo de polkit diga qué se va a hacer.
const HelperPath = "/usr/lib/cactus/cactus-helper"

// ErrNoPkexec indica que pkexec no está instalado.
var ErrNoPkexec error = noPkexecError{}

// noPkexecError traduce el mensaje al mostrarlo (no al arrancar).
type noPkexecError struct{}

func (noPkexecError) Error() string {
	return i18n.T("pkexec no está instalado: hace falta el paquete polkit")
}

// Run ejecuta name con args como root a través de pkexec.
// pkexec necesita la ruta absoluta del programa y limpia el entorno, así que
// no sirve para lanzar apps gráficas: solo para comandos de consola.
func Run(ctx context.Context, name string, args ...string) error {
	return RunTo(ctx, os.Stdout, name, args...)
}

// RunTo es Run con la salida (y los errores) en out. El pedido de
// contraseña no pasa por out: lo muestra pkttyagent directo en la terminal
// (o el diálogo de polkit, si no hay terminal).
func RunTo(ctx context.Context, out io.Writer, name string, args ...string) error {
	pk, err := exec.LookPath("pkexec")
	if err != nil {
		return ErrNoPkexec
	}
	abs, err := exec.LookPath(name)
	if err != nil {
		return i18n.Errorf("no se encontró %s: %w", name, err)
	}
	cmd := exec.CommandContext(ctx, pk, append([]string{abs}, args...)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, out, out
	defer ttyAgent()()
	return cmd.Run()
}

// RunScript ejecuta un script de bash como root con un solo pedido de
// contraseña. Se usa para agrupar pasos (instalar paquetes, configurar
// servicios) y no pedir la contraseña varias veces.
func RunScript(ctx context.Context, script string) error {
	pk, err := exec.LookPath("pkexec")
	if err != nil {
		return ErrNoPkexec
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, pk, bash, "-c", script)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	defer ttyAgent()()
	return cmd.Run()
}
