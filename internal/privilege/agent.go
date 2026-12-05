package privilege

import (
	"context"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// shellAgent dice si cactushell es el agente de polkit de la sesión (su
// ventana pide la contraseña). Variable para las pruebas.
var shellAgent = func() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "qs", "-c", "cactus", "ipc", "call", "polkit", "registered").Output()
	return err == nil && strings.TrimSpace(string(out)) == "true"
}

// ttyAgent arranca pkttyagent para este proceso si hay una terminal, y
// devuelve la función que lo para.
//
// pkexec trae un agente de texto propio para cuando no hay diálogo gráfico,
// pero con polkit 127 y 128 falla aunque la contraseña sea correcta
// ("AUTHENTICATION FAILED", "No session for cookie"; polkit-org/polkit#686):
// pkexec es setuid y el que verifica la contraseña lo ve como root. pkttyagent
// corre como el usuario y no tiene ese problema. Registrado para este
// proceso (el padre de pkexec), es el que atiende el pedido, en la terminal.
//
// Si cactushell está corriendo y es el agente de la sesión, no hace falta:
// la contraseña se pide en su ventana.
func ttyAgent() (stop func()) {
	noop := func() {}
	if shellAgent() {
		return noop
	}
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return noop // sin terminal: queda el diálogo gráfico
	}
	tty.Close()
	bin, err := exec.LookPath("pkttyagent")
	if err != nil {
		return noop
	}
	r, w, err := os.Pipe()
	if err != nil {
		return noop
	}
	defer r.Close()
	cmd := exec.Command(bin, "--process", strconv.Itoa(os.Getpid()), "--notify-fd", "3")
	cmd.ExtraFiles = []*os.File{w} // queda como descriptor 3
	if err := cmd.Start(); err != nil {
		w.Close()
		return noop
	}
	w.Close()
	// pkttyagent cierra el descriptor cuando quedó registrado (o si falla).
	ready := make(chan struct{})
	go func() {
		io.Copy(io.Discard, r)
		close(ready)
	}()
	select {
	case <-ready:
	case <-time.After(10 * time.Second):
	}
	return func() {
		// Con SIGTERM deja la terminal como estaba.
		cmd.Process.Signal(syscall.SIGTERM)
		exited := make(chan struct{})
		go func() {
			cmd.Wait()
			close(exited)
		}()
		select {
		case <-exited:
		case <-time.After(2 * time.Second):
			cmd.Process.Kill()
			<-exited
		}
	}
}
