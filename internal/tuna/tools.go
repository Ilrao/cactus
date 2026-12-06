package tuna

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"github.com/Oarrrr/cactus/internal/snapshot"
)

// Tool es una acción que Tuna puede ejecutar en la máquina.
type Tool struct {
	Name        string
	Description string
	Properties  map[string]any // JSON Schema de cada parámetro
	Required    []string
	Run         func(ctx context.Context, input json.RawMessage) (string, error)
	// AllowLocked marca las herramientas que se pueden usar con la pantalla
	// bloqueada: solo las que leen, nunca las que cambian algo.
	AllowLocked bool
}

// Env es lo que las herramientas necesitan del sistema. En los tests se
// reemplaza por funciones falsas.
type Env struct {
	Apps func() []App
	// Spawn abre un programa gráfico desacoplado de Tuna.
	Spawn func(args []string) error
	// Shell ejecuta un comando de bash y devuelve la salida combinada.
	Shell func(ctx context.Context, command string, asRoot bool) (string, int, error)
	// Info responde una consulta de solo lectura (hora, batería…).
	Info func(ctx context.Context, kind string) (string, error)
	// Media ejecuta un comando de música o volumen ya armado y validado.
	Media func(ctx context.Context, args []string) error
}

// InfoKinds son las consultas que acepta system_info.
var InfoKinds = []string{"time", "battery", "volume", "now_playing", "network"}

// systemInfoTool lee datos del sistema sin cambiar nada.
func systemInfoTool(env Env) Tool {
	return Tool{
		Name:        "system_info",
		Description: "Consulta datos del sistema sin cambiar nada: time (fecha y hora), battery (batería), volume (volumen), now_playing (qué música suena) o network (conexión).",
		Properties: map[string]any{
			"kind": map[string]any{"type": "string", "enum": InfoKinds, "description": "Qué dato consultar."},
		},
		Required:    []string{"kind"},
		AllowLocked: true,
		Run: func(ctx context.Context, in json.RawMessage) (string, error) {
			var p struct {
				Kind string `json:"kind"`
			}
			if err := json.Unmarshal(in, &p); err != nil {
				return "", err
			}
			for _, k := range InfoKinds {
				if k == p.Kind {
					return env.Info(ctx, p.Kind)
				}
			}
			return "", fmt.Errorf("consulta desconocida: %q", p.Kind)
		},
	}
}

// MediaActions son las acciones de media_control.
var MediaActions = []string{"play_pause", "play", "pause", "next", "previous", "volume_set", "volume_up", "volume_down", "mute_toggle"}

// mediaCommand traduce una acción a un comando fijo. El volumen se limita
// a 0–100 %, como las teclas de Niri.
func mediaCommand(action string, percent *int) ([]string, error) {
	sink := "@DEFAULT_AUDIO_SINK@"
	switch action {
	case "play_pause":
		return []string{"playerctl", "play-pause"}, nil
	case "play":
		return []string{"playerctl", "play"}, nil
	case "pause":
		return []string{"playerctl", "pause"}, nil
	case "next":
		return []string{"playerctl", "next"}, nil
	case "previous":
		return []string{"playerctl", "previous"}, nil
	case "volume_up":
		return []string{"wpctl", "set-volume", "-l", "1.0", sink, "5%+"}, nil
	case "volume_down":
		return []string{"wpctl", "set-volume", sink, "5%-"}, nil
	case "mute_toggle":
		return []string{"wpctl", "set-mute", sink, "toggle"}, nil
	case "volume_set":
		if percent == nil {
			return nil, fmt.Errorf("volume_set necesita percent")
		}
		p := min(max(*percent, 0), 100)
		return []string{"wpctl", "set-volume", sink, fmt.Sprintf("%d%%", p)}, nil
	}
	return nil, fmt.Errorf("acción desconocida: %q", action)
}

// mediaControlTool controla la música y el volumen. Se permite con la
// pantalla bloqueada porque hace lo mismo que las teclas multimedia, que
// Niri ya deja usar bloqueada.
func mediaControlTool(env Env) Tool {
	return Tool{
		Name:        "media_control",
		Description: "Controla la música y el volumen: play_pause, play, pause, next, previous, volume_up, volume_down, mute_toggle, o volume_set con percent (0 a 100).",
		Properties: map[string]any{
			"action":  map[string]any{"type": "string", "enum": MediaActions},
			"percent": map[string]any{"type": "integer", "minimum": 0, "maximum": 100, "description": "Solo para volume_set."},
		},
		Required:    []string{"action"},
		AllowLocked: true,
		Run: func(ctx context.Context, in json.RawMessage) (string, error) {
			var p struct {
				Action  string `json:"action"`
				Percent *int   `json:"percent"`
			}
			if err := json.Unmarshal(in, &p); err != nil {
				return "", err
			}
			cmd, err := mediaCommand(p.Action, p.Percent)
			if err != nil {
				return "", err
			}
			if err := env.Media(ctx, cmd); err != nil {
				return "", err
			}
			return "Hecho: " + strings.Join(cmd, " "), nil
		},
	}
}

// LockedTools son las herramientas con la pantalla bloqueada: leer datos
// y manejar la música y el volumen, nada más.
func LockedTools(env Env) []Tool {
	return []Tool{systemInfoTool(env), mediaControlTool(env)}
}

// Tools son las herramientas de Tuna.
func Tools(env Env) []Tool {
	return []Tool{
		{
			Name: "open_app",
			Description: "Abre una aplicación instalada buscándola por nombre (por ejemplo \"android studio\", \"firefox\", \"terminal\"). " +
				"Si hay varias parecidas, devuelve las opciones para que elijas y vuelvas a llamarla con el nombre exacto.",
			Properties: map[string]any{
				"name": map[string]any{"type": "string", "description": "Nombre de la app, como lo diría una persona."},
			},
			Required: []string{"name"},
			Run: func(_ context.Context, in json.RawMessage) (string, error) {
				var p struct {
					Name string `json:"name"`
				}
				if err := json.Unmarshal(in, &p); err != nil {
					return "", err
				}
				return openApp(env, p.Name)
			},
		},
		{
			Name: "run_command",
			Description: "Ejecuta un comando de bash en la computadora del usuario y devuelve la salida y el código de salida. " +
				"Sirve para todo: controlar Niri (niri msg), volumen (wpctl), brillo (brightnessctl), música (playerctl), " +
				"paquetes, archivos, red, y comandos de cactus. Con as_root=true corre como root con pkexec, que le pide la " +
				"contraseña al usuario; nunca uses sudo.",
			Properties: map[string]any{
				"command": map[string]any{"type": "string", "description": "Comando de bash."},
				"as_root": map[string]any{"type": "boolean", "description": "true si necesita permisos de administrador."},
			},
			Required: []string{"command"},
			Run: func(ctx context.Context, in json.RawMessage) (string, error) {
				var p struct {
					Command string `json:"command"`
					AsRoot  bool   `json:"as_root"`
				}
				if err := json.Unmarshal(in, &p); err != nil {
					return "", err
				}
				if strings.Contains(" "+p.Command+" ", " sudo ") {
					return "", fmt.Errorf("no se usa sudo: repetí el comando sin sudo y con as_root=true")
				}
				out, code, err := env.Shell(ctx, p.Command, p.AsRoot)
				if err != nil {
					return "", err
				}
				return fmt.Sprintf("código de salida: %d\n%s", code, out), nil
			},
		},
		systemInfoTool(env),
		mediaControlTool(env),
	}
}

func openApp(env Env, name string) (string, error) {
	matches := FindApps(env.Apps(), name)
	if len(matches) == 0 {
		return "", fmt.Errorf("no encontré ninguna app instalada que se llame %q", name)
	}
	best := matches[0]
	// Si hay empate entre los primeros, se pregunta en vez de adivinar.
	if len(matches) > 1 && normalize(best.Name) != normalize(name) && normalize(best.ID) != normalize(name) {
		var names []string
		for i, m := range matches {
			if i == 6 {
				break
			}
			names = append(names, m.Name)
		}
		if len(names) > 1 {
			return "Encontré varias: " + strings.Join(names, ", ") + ". Llamá otra vez con el nombre exacto.", nil
		}
	}
	if best.Terminal {
		return "", fmt.Errorf("%s es una app de terminal: abrila con run_command dentro de la terminal", best.Name)
	}
	if err := env.Spawn(best.Exec); err != nil {
		return "", err
	}
	return "Abrí " + best.Name + ".", nil
}

// SystemEnv es el Env real.
func SystemEnv(home string) Env {
	return Env{
		Apps: func() []App { return LoadApps(AppDirs(home)) },
		Spawn: func(args []string) error {
			// Dentro de Niri se pide a Niri que lo abra, así la app hereda el
			// entorno de la sesión gráfica.
			if os.Getenv("NIRI_SOCKET") != "" {
				return exec.Command("niri", append([]string{"msg", "action", "spawn", "--"}, args...)...).Run()
			}
			cmd := exec.Command(args[0], args[1:]...)
			cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
			if err := cmd.Start(); err != nil {
				return err
			}
			return cmd.Process.Release()
		},
		Info: systemInfo,
		Media: func(ctx context.Context, args []string) error {
			out, err := exec.CommandContext(ctx, args[0], args[1:]...).CombinedOutput()
			if err != nil {
				return fmt.Errorf("%s: %v: %s", args[0], err, strings.TrimSpace(string(out)))
			}
			return nil
		},
		Shell: func(ctx context.Context, command string, asRoot bool) (string, int, error) {
			ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
			defer cancel()
			args := shellArgs(command, asRoot)
			cmd := exec.CommandContext(ctx, args[0], args[1:]...)
			var out bytes.Buffer
			cmd.Stdout, cmd.Stderr = &out, &out
			err := cmd.Run()
			code := 0
			if ee, ok := err.(*exec.ExitError); ok {
				code, err = ee.ExitCode(), nil
			}
			// Los cambios como root quedan entre dos snapshots: se guardan
			// para poder deshacerlos (cactus tuna undo).
			text, pres := snapshot.TakeMarkers(out.String())
			for _, pre := range pres {
				_ = RecordUndo(home, pre, command)
			}
			return limit(text, 8000), code, err
		},
	}
}

// shellArgs arma el comando a ejecutar. Los de root van con pkexec y entre
// dos snapshots (salvo los de pacman, que ya los saca snap-pac).
func shellArgs(command string, asRoot bool) []string {
	if !asRoot {
		return []string{"bash", "-c", command}
	}
	args := []string{"bash", "-c", command}
	if snapshot.NeedsOwnSnapshot(command) {
		args = snapshot.Wrap(command, "Tuna: "+command)
	}
	return append([]string{"pkexec"}, args...)
}

// limit recorta salidas largas para no llenar la conversación.
func limit(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n/2] + "\n…(recortado)…\n" + s[len(s)-n/2:]
}
