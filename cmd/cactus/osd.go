package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/system"
	"github.com/oarpy/cactus/internal/weather"
)

// osdCmd: lo que cactushell no puede saber sola y muestra en el OSD (el
// cartelito de abajo con el volumen, el brillo, el teclado y Bloq Mayús).
//
//	cactus osd brightness up|down   cambia el brillo y avisa a la shell
//	cactus osd watch-capslock       imprime on/off cada vez que cambia Bloq Mayús
func osdCmd(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return i18n.New("uso: cactus osd brightness up|down | watch-capslock")
	}
	switch args[0] {
	case "brightness":
		if len(args) != 2 || (args[1] != "up" && args[1] != "down") {
			return i18n.New("uso: cactus osd brightness up|down")
		}
		step := "+5%"
		if args[1] == "down" {
			step = "5%-"
		}
		out, err := exec.CommandContext(ctx, "brightnessctl", "--class=backlight", "-m", "set", step).Output()
		if err != nil {
			return err
		}
		if pct, ok := brightnessPercent(string(out)); ok {
			// Sin la shell corriendo no hay OSD: no es un error.
			exec.CommandContext(ctx, "qs", "-c", "cactus", "ipc", "call", "osd", "brightness", pct).Run()
		}
		return nil
	case "watch-capslock":
		parent := os.Getppid()
		alive := func() bool { return os.Getppid() == parent }
		return watchCapsLock(ctx, os.Stdout, capsLockLEDs, 250*time.Millisecond, alive)
	}
	return i18n.New("uso: cactus osd brightness up|down | watch-capslock")
}

// brightnessPercent saca el porcentaje de la salida de `brightnessctl -m`
// (dispositivo,clase,actual,porcentaje%,máximo).
func brightnessPercent(out string) (string, bool) {
	f := strings.Split(strings.TrimSpace(strings.Split(out, "\n")[0]), ",")
	if len(f) < 4 || !strings.HasSuffix(f[3], "%") {
		return "", false
	}
	return strings.TrimSuffix(f[3], "%"), true
}

// capsLockLEDs son los LED de Bloq Mayús de los teclados conectados.
var capsLockLEDs = func() []string {
	m, _ := filepath.Glob("/sys/class/leds/*::capslock/brightness")
	return m
}

// watchCapsLock imprime "on" u "off" al empezar y cada vez que cambia. El
// kernel no avisa los cambios de los LED, así que se lee cada `every`.
// Termina cuando la shell que lo abrió ya no está (alive da false: el
// proceso quedó huérfano) o no se le puede escribir: si cactushell se cierra
// de golpe, no queda leyendo para siempre.
func watchCapsLock(ctx context.Context, out io.Writer, leds func() []string, every time.Duration, alive func() bool) error {
	last := ""
	for {
		if !alive() {
			return nil
		}
		state := "off"
		for _, p := range leds() {
			if b, err := os.ReadFile(p); err == nil && strings.TrimSpace(string(b)) != "0" {
				state = "on"
				break
			}
		}
		if state != last {
			if _, err := fmt.Fprintln(out, state); err != nil {
				return nil
			}
			last = state
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(every):
		}
	}
}

// weatherCmd: cactus weather [--json] [--lang <idioma>] [lugar]. Sin lugar,
// el de la IP; sin idioma, español.
func weatherCmd(ctx context.Context, args []string) error {
	asJSON := false
	lang := ""
	var rest []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--json" {
			asJSON = true
		} else if a == "--lang" && i+1 < len(args) {
			lang = system.UILanguage(args[i+1])
			i++
		} else {
			rest = append(rest, a)
		}
	}
	r, err := weather.Get(ctx, strings.Join(rest, " "), lang, time.Now())
	if asJSON {
		out := map[string]any{"report": r}
		if err != nil {
			out = map[string]any{"error": err.Error()}
		}
		return json.NewEncoder(os.Stdout).Encode(out)
	}
	if err != nil {
		return err
	}
	fmt.Println(i18n.Tf("%s: %d° (%s), sensación %d°", r.Place, r.Temp, r.Desc, r.Feels))
	for _, d := range r.Days {
		fmt.Printf("  %-4s %d° / %d°\n", d.Label, d.Max, d.Min)
	}
	return nil
}
