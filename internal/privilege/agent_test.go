package privilege

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Con una terminal, ttyAgent registra pkttyagent para este proceso, espera
// a que avise que quedó listo y lo para al final.
func TestTTYAgent(t *testing.T) {
	if f, err := os.OpenFile("/dev/tty", os.O_RDWR, 0); err != nil {
		t.Skip("sin terminal")
	} else {
		f.Close()
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	fake := `#!/bin/sh
echo "args $*" >> "` + log + `"
sleep 0.3
echo ready >> "` + log + `"
exec 3>&-
trap 'echo stopped >> "` + log + `"; exit 0' TERM
while :; do sleep 0.05; done
`
	if err := os.WriteFile(filepath.Join(dir, "pkttyagent"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))

	stop := ttyAgent()
	b, _ := os.ReadFile(log)
	want := "args --process " + strconv.Itoa(os.Getpid()) + " --notify-fd 3\nready\n"
	if string(b) != want {
		t.Fatalf("antes de pkexec el agente tiene que estar listo:\n%q", b)
	}
	stop()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if b, _ = os.ReadFile(log); strings.HasSuffix(string(b), "stopped\n") {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("el agente no se paró: %q", b)
}

// Sin pkttyagent no pasa nada: queda el diálogo gráfico.
func TestTTYAgentMissing(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	ttyAgent()()
}
