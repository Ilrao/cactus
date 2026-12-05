package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

// Si cactushell se cae enseguida, se reintenta esperando cada vez más y,
// al final, se anota que no arranca.
func TestSuperviseShellGivesUp(t *testing.T) {
	var waits []time.Duration
	runs := 0
	var log bytes.Buffer
	err := superviseShell(context.Background(), &log, func(out io.Writer) error {
		runs++
		io.WriteString(out, "ERROR: algo\n")
		return errors.New("exit status 255")
	}, func(d time.Duration) { waits = append(waits, d) })
	if err == nil || runs != 6 {
		t.Fatalf("err=%v runs=%d", err, runs)
	}
	if got := len(waits); got != 5 || waits[0] != 2*time.Second || waits[4] != 30*time.Second {
		t.Fatalf("esperas: %v", waits)
	}
	if !strings.Contains(log.String(), "ERROR: algo") || !strings.Contains(log.String(), "no arranca") {
		t.Fatalf("registro:\n%s", log.String())
	}
}

// Si termina bien (qs kill, cerrar la sesión), no se reabre.
func TestSuperviseShellStopsOnCleanExit(t *testing.T) {
	runs := 0
	err := superviseShell(context.Background(), io.Discard, func(io.Writer) error {
		runs++
		if runs == 1 {
			return errors.New("se cayó")
		}
		return nil
	}, func(time.Duration) {})
	if err != nil || runs != 2 {
		t.Fatalf("err=%v runs=%d", err, runs)
	}
}
