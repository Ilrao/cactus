package termcolors

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Oarrrr/cactus/internal/theme"
)

func TestSequences(t *testing.T) {
	seq := Sequences(theme.Palettes["oasis"])
	p := theme.Palettes["oasis"]
	for _, want := range []string{
		"\x1b]4;0;" + p.ANSI[0] + "\x07",
		"\x1b]4;15;" + p.ANSI[15] + "\x07",
		"\x1b]10;" + p.Foreground + "\x07",
		"\x1b]11;" + p.Background + "\x07",
		"\x1b]12;" + p.Cursor + "\x07",
		"\x1b]17;" + p.Selection + "\x07",
	} {
		if !strings.Contains(seq, want) {
			t.Errorf("falta %q", want)
		}
	}
}

func TestBroadcast(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"0", "3", "ptmx", "notas"} {
		os.WriteFile(filepath.Join(dir, name), nil, 0o600)
	}
	if n := Broadcast(dir, os.Getuid(), "hola"); n != 2 {
		t.Fatalf("llegó a %d", n)
	}
	for name, want := range map[string]string{"0": "hola", "3": "hola", "ptmx": "", "notas": ""} {
		if b, _ := os.ReadFile(filepath.Join(dir, name)); string(b) != want {
			t.Errorf("%s: %q", name, b)
		}
	}
	// De otro usuario: no se toca.
	if n := Broadcast(dir, os.Getuid()+1, "x"); n != 0 {
		t.Fatal("escribió en terminales de otro usuario")
	}
	if n := Broadcast(filepath.Join(dir, "no-existe"), os.Getuid(), "x"); n != 0 {
		t.Fatal(n)
	}
}
