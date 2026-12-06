package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/oarpy/cactus/internal/agents"
	"github.com/oarpy/cactus/internal/i18n"
)

func agentsEnv() (agents.Env, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return agents.Env{}, err
	}
	return agents.Env{
		Home:     home,
		LookPath: exec.LookPath,
		Run: func(ctx context.Context, name string, args ...string) error {
			b, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
			if err != nil {
				return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(b)))
			}
			return nil
		},
	}, nil
}

// agentsCmd: cactus agents [list [--json]] | apply [agente…].
func agentsCmd(ctx context.Context, args []string) error {
	sub := "list"
	if len(args) > 0 {
		sub, args = args[0], args[1:]
	}
	e, err := agentsEnv()
	if err != nil {
		return err
	}
	switch sub {
	case "list", "status":
		st := agents.Status(e)
		if len(args) > 0 && args[0] == "--json" {
			return json.NewEncoder(os.Stdout).Encode(st)
		}
		yes := func(b bool, s string) string {
			if b {
				return s
			}
			return "-"
		}
		fmt.Printf("%-12s %-20s %-10s %-4s %s\n", "ID", i18n.T("AGENTE"), i18n.T("INSTALADO"), "KIT", i18n.T("MEMORIA"))
		si := i18n.T("sí")
		for _, s := range st {
			fmt.Printf("%-12s %-20s %-10s %-4s %s\n", s.ID, s.Label, yes(s.Installed, si), yes(s.Kit, si), yes(s.Memory, si))
		}
		if _, err := exec.LookPath(agents.EngramBin); err != nil {
			fmt.Println("\n" + i18n.T("Engram no está instalado: cactus pkg install engram-bin"))
		}
		return nil
	case "apply":
		ids := args
		if len(ids) == 0 {
			for _, a := range agents.All {
				if e.Installed(a) {
					ids = append(ids, a.ID)
				}
			}
			if len(ids) == 0 {
				return i18n.New("no hay agentes de código instalados (se ven con cactus agents list)")
			}
		}
		acts, err := agents.ApplyAll(ctx, e, ids)
		for _, l := range acts {
			fmt.Println("•", i18n.T(l))
		}
		return err
	}
	return i18n.New("uso: cactus agents [list [--json]] | apply [agente…]")
}
