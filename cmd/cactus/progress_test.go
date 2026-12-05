package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestLineWriter(t *testing.T) {
	var log bytes.Buffer
	lines := make(chan string, 20)
	w := &lineWriter{log: &log, lines: lines}
	calls := 0
	w.whenMarker(func() { calls++ })

	w.Write([]byte("bajando 10%\rbajando 50%\rbaj"))
	w.Write([]byte("ando 100%\n::cactus:: phase repo\n(1/2) installing niri\n::cactus:: phase root\n"))
	close(lines)
	var got []string
	for l := range lines {
		got = append(got, l)
	}
	want := "bajando 10%|bajando 50%|bajando 100%|::cactus:: phase repo|(1/2) installing niri|::cactus:: phase root"
	if strings.Join(got, "|") != want {
		t.Fatalf("%q", got)
	}
	if calls != 1 {
		t.Fatalf("el aviso de contraseña tiene que dispararse una vez, fueron %d", calls)
	}
	if !strings.Contains(log.String(), "bajando 50%\rbajando 100%") {
		t.Fatal("el registro guarda la salida tal cual")
	}
}
