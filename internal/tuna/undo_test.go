package tuna

import (
	"context"
	"strings"
	"testing"
)

func TestUndoGroupsByTurn(t *testing.T) {
	home := t.TempDir()
	first := BeginTurn(home)
	RecordUndo(home, 10, "systemctl enable sshd")
	second := BeginTurn(home)
	if first == second {
		t.Fatal("dos pedidos con el mismo turno")
	}
	RecordUndo(home, 12, "sed -i ... /etc/hosts")
	RecordUndo(home, 14, "systemctl restart NetworkManager")

	if got := TurnUndo(home, first); len(got) != 1 || got[0].Pre != 10 {
		t.Fatalf("primer pedido: %+v", got)
	}
	last := LastUndo(home)
	if len(last) != 2 || last[0].Pre != 12 || last[1].Pre != 14 {
		t.Fatalf("último pedido: %+v", last)
	}
	if err := DropUndo(home, second); err != nil {
		t.Fatal(err)
	}
	if last := LastUndo(home); len(last) != 1 || last[0].Pre != 10 {
		t.Fatalf("después de deshacer queda el anterior: %+v", last)
	}
}

func TestShellNotifier(t *testing.T) {
	var calls []string
	s := &Shell{Call: func(_ context.Context, args ...string) error {
		calls = append(calls, strings.Join(args, "|"))
		return nil
	}}
	s.Listening()
	s.Heard("-rf pedido\ncon  dos líneas")
	s.Answer("listo", 2)
	want := []string{"listening", "heard|–rf pedido con dos líneas", "answer|listo|2"}
	if strings.Join(calls, ",") != strings.Join(want, ",") {
		t.Fatalf("llamadas: %q", calls)
	}

	// Sin shell no se insiste en cada aviso.
	n := 0
	off := &Shell{Call: func(context.Context, ...string) error { n++; return context.DeadlineExceeded }}
	off.Thinking()
	off.Tool("algo")
	off.Idle()
	if n != 1 {
		t.Fatalf("con la shell apagada se intentó %d veces", n)
	}

	// nil (sin quickshell) no hace nada.
	var none *Shell
	none.Answer("x", 0)
	none.Level(0.5)
}
