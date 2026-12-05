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

// LockedTools son las herramientas con la pantalla bloqueada: solo lectura.
func LockedTools(env Env) []Tool {
	return []Tool{systemInfoTool(env)}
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
		Shell: func(ctx context.Context, command string, asRoot bool) (string, int, error) {
			ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
			defer cancel()
			args := []string{"bash", "-c", command}
			if asRoot {
				args = append([]string{"pkexec"}, args...)
			}
			cmd := exec.CommandContext(ctx, args[0], args[1:]...)
			var out bytes.Buffer
			cmd.Stdout, cmd.Stderr = &out, &out
			err := cmd.Run()
			code := 0
			if ee, ok := err.(*exec.ExitError); ok {
				code, err = ee.ExitCode(), nil
			}
			return limit(out.String(), 8000), code, err
		},
	}
}

// limit recorta salidas largas para no llenar la conversación.
func limit(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n/2] + "\n…(recortado)…\n" + s[len(s)-n/2:]
}
