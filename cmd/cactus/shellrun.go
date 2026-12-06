package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/oarpy/cactus/internal/i18n"
)

// shellLogPath es donde queda lo que imprime cactushell.
func shellLogPath() string {
	dir := os.Getenv("XDG_STATE_HOME")
	if dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(dir, "cactus", "shell.log")
}

// shellRunning dice si cactushell está corriendo (responde por IPC).
func shellRunning(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "qs", "-c", "cactus", "ipc", "show").Run() == nil
}

// shellCmd: cactus shell. Lo arranca Niri: corre cactushell (qs -c cactus),
// guarda lo que imprime en ~/.local/state/cactus/shell.log y, si se cierra
// con error, la vuelve a abrir (esperando cada vez un poco más; si se cae
// enseguida varias veces seguidas, deja de intentar y lo anota). Con
// --restart-if-down solo la abre si no está corriendo.
func shellCmd(ctx context.Context, args []string) error {
	if len(args) > 0 && args[0] == "--restart-if-down" {
		if shellRunning(ctx) {
			return nil
		}
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		c := exec.Command(exe, "shell")
		c.Stdin, c.Stdout, c.Stderr = nil, nil, nil
		if err := c.Start(); err != nil {
			return err
		}
		return c.Process.Release()
	}
	// Una sola cactushell: dos a la vez se pelean el bloqueo, el agente de
	// polkit y las notificaciones (y el registro).
	if shellRunning(ctx) {
		fmt.Println(i18n.T("cactushell ya está corriendo."))
		return nil
	}
	path := shellLogPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	log, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	defer log.Close()
	return superviseShell(ctx, log, func(out io.Writer) error {
		// --no-duplicate: si otra arrancó mientras tanto, esta no.
		c := exec.CommandContext(ctx, "qs", "-c", "cactus", "--no-duplicate")
		c.Stdout, c.Stderr = out, out
		return c.Run()
	}, time.Sleep)
}

// superviseShell corre run hasta que termine bien. Si falla, espera y la
// repite: 2, 4, 8, 16 y 30 segundos. Si estuvo andando más de un minuto
// antes de caerse, vuelve a empezar la cuenta.
func superviseShell(ctx context.Context, log io.Writer, run func(io.Writer) error, sleep func(time.Duration)) error {
	const tries = 6
	wait := 2 * time.Second
	for i := 0; i < tries; i++ {
		fmt.Fprintf(log, "--- cactushell %s\n", time.Now().Format(time.DateTime))
		start := time.Now()
		err := run(log)
		if err == nil || ctx.Err() != nil {
			return nil
		}
		fmt.Fprintf(log, "--- cactushell se cerró: %v\n", err)
		if time.Since(start) > time.Minute {
			i, wait = 0, 2*time.Second
		}
		if i == tries-1 {
			break
		}
		sleep(wait)
		wait = min(wait*2, 30*time.Second)
	}
	fmt.Fprintln(log, "--- cactushell no arranca: revisá los errores de arriba")
	return i18n.Errorf("cactushell no arranca: mirá %s", shellLogPath())
}
