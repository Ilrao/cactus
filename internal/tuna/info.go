package tuna

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/Oarrrr/cactus/internal/desktop"
)

var (
	dias  = []string{"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado"}
	meses = []string{"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"}
)

// FormatTime escribe fecha y hora en español.
func FormatTime(t time.Time) string {
	return fmt.Sprintf("%s %d de %s de %d, %02d:%02d", dias[t.Weekday()], t.Day(), meses[t.Month()-1], t.Year(), t.Hour(), t.Minute())
}

// batteryIn lee la batería desde /sys/class/power_supply.
func batteryIn(root string) string {
	dirs, _ := filepath.Glob(filepath.Join(root, "BAT*"))
	if len(dirs) == 0 {
		return "Esta computadora no tiene batería."
	}
	read := func(f string) string {
		b, _ := os.ReadFile(filepath.Join(dirs[0], f))
		return strings.TrimSpace(string(b))
	}
	estado := map[string]string{"Charging": "cargando", "Discharging": "descargándose", "Full": "llena", "Not charging": "enchufada, sin cargar"}[read("status")]
	if estado == "" {
		estado = strings.ToLower(read("status"))
	}
	return fmt.Sprintf("Batería al %s%%, %s.", read("capacity"), estado)
}

func output(ctx context.Context, name string, args ...string) string {
	out, err := exec.CommandContext(ctx, name, args...).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// systemInfo responde las consultas de system_info sin cambiar nada.
func systemInfo(ctx context.Context, kind string) (string, error) {
	switch kind {
	case "time":
		return FormatTime(time.Now()), nil
	case "battery":
		return batteryIn("/sys/class/power_supply"), nil
	case "volume":
		if v := output(ctx, "wpctl", "get-volume", "@DEFAULT_AUDIO_SINK@"); v != "" {
			return v, nil
		}
		return "No pude leer el volumen.", nil
	case "now_playing":
		if v := output(ctx, "playerctl", "metadata", "--format", "{{artist}} - {{title}} ({{status}})"); v != "" {
			return v, nil
		}
		return "No está sonando nada.", nil
	case "network":
		if v := output(ctx, "nmcli", "-t", "-f", "NAME,TYPE", "connection", "show", "--active"); v != "" {
			return v, nil
		}
		return "Sin conexión.", nil
	}
	return "", fmt.Errorf("consulta desconocida: %q", kind)
}

// ScreenLocked informa si la pantalla está bloqueada (la de cactushell o swaylock).
func ScreenLocked() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return desktop.Locked(ctx)
}
