package setup

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/oarpy/cactus/internal/display"
	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/system"
	"github.com/oarpy/cactus/internal/theme"
)

// niriInclude es la línea que cactus agrega al final de config.kdl. Como
// en Niri los include son posicionales, lo de cactus pisa lo que esté antes
// y lo que el usuario escriba después pisa a cactus.
const niriInclude = `include "cactus.kdl"`

const niriConfigHeader = `// Tu configuración de Niri.
// cactus guarda la suya en cactus.kdl; lo que escribas debajo del include
// tiene prioridad sobre lo de cactus.
`

type niriData struct {
	XKB, Variant         string
	Gaps, Ring, Radius   int
	Accent, Inactive     string
	Terminal, Browser    []string
	Tuna                 []string // terminal flotante con cactus tuna
	TunaVoice            []string // hablarle a Tuna: sin terminal, se ve en el notch
	CactusBin            string   // ruta absoluta de cactus: Niri no siempre tiene ~/.local/bin en el PATH
	Files                []string
	HasFiles, HasBrowser bool
}

var niriTemplate = template.Must(template.New("niri").Funcs(template.FuncMap{
	"args": func(a []string) string {
		q := make([]string, len(a))
		for i, s := range a {
			q[i] = `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
		}
		return strings.Join(q, " ")
	},
}).Parse(`// Generado por cactus. No lo edites: se regenera con cactus setup.
// Para cambiar algo, escribilo en config.kdl debajo de la línea include.

input {
    keyboard {
        xkb {
            layout "{{.XKB}}"
{{- if .Variant}}
            variant "{{.Variant}}"
{{- end}}
        }
        numlock
    }
    touchpad {
        tap
        natural-scroll
    }
}

layout {
    gaps {{.Gaps}}
    center-focused-column "never"
    // Una sola ventana queda en el medio, no pegada a la izquierda.
    always-center-single-column
    preset-column-widths {
        proportion 0.33333
        proportion 0.5
        proportion 0.66667
    }
    default-column-width { proportion 0.5; }
    focus-ring {
        width {{.Ring}}
        active-color "{{.Accent}}"
        inactive-color "{{.Inactive}}"
    }
    border {
        off
    }
}

prefer-no-csd

hotkey-overlay {
    skip-at-startup
}

screenshot-path "~/Pictures/Screenshots/%Y-%m-%d %H-%M-%S.png"


// cactushell: barra, dock y lo demás. cactus shell la corre, guarda su
// registro en ~/.local/state/cactus/shell.log y la reabre si se cae.
spawn-at-startup "{{.CactusBin}}" "shell"

// Si la instalación limpia terminó antes de reiniciar (cactus finish),
// completa lo que necesita la sesión abierta. Si no, no hace nada.
spawn-at-startup "{{.CactusBin}}" "setup" "--pending"

// Fondo de pantalla elegido con Mod+W.
spawn-at-startup "{{.CactusBin}}" "wallpaper" "restore"

// Luces RGB como quedaron en el panel (sin OpenRGB no hace nada).
spawn-at-startup "{{.CactusBin}}" "rgb" "restore"

// Modelo local de Tuna cargado en la GPU desde el arranque (solo con
// provider = "ollama" en tuna.toml; si no, no hace nada).
spawn-at-startup "{{.CactusBin}}" "tuna" "warm"

window-rule {
    geometry-corner-radius {{.Radius}}
    clip-to-geometry true
}

// Las terminales se abren flotantes, en el medio de la pantalla (Niri
// centra las ventanas flotantes nuevas). Mod+V las pasa al mosaico.
window-rule {
    match app-id=r#"^(com\.mitchellh\.ghostty|foot|footclient|kitty|Alacritty)$"#
    open-floating true
    default-column-width { proportion 0.3; }
    default-window-height { proportion 0.33; }
}

// Tuna y las herramientas de cactus (instalar paquetes…) se abren en una
// ventana flotante.
window-rule {
    match app-id=r#"^dev\.cactus\.(tuna|tool)$"#
    open-floating true
    default-column-width { fixed 760; }
    default-window-height { fixed 520; }
}

// Juegos: con VRR en "Solo en juegos", se activa mientras uno está a la vista.
window-rule {
    match app-id=r#"^steam_app_"#
    match app-id="gamescope"
    variable-refresh-rate true
}

binds {
    Mod+Shift+Slash { show-hotkey-overlay; }

    Mod+Return hotkey-overlay-title="Abrir la terminal con tmux" { spawn {{args .Terminal}}; }
    Mod+Space hotkey-overlay-title="Launcher" { spawn "qs" "-c" "cactus" "ipc" "call" "launcher" "toggle"; }
    Mod+T hotkey-overlay-title="Escribirle a Tuna" { spawn {{args .Tuna}}; }
    Mod+Shift+T hotkey-overlay-title="Hablarle a Tuna" { spawn {{args .TunaVoice}}; }
    // Lo mismo con Ctrl+Espacio. Niri se queda con la tecla en todas las apps
    // (por eso tmux usa Ctrl+B de prefijo); repeat=false para que dejarla
    // apretada no abra varias escuchas.
    Ctrl+Space repeat=false hotkey-overlay-title="Hablarle a Tuna" { spawn {{args .TunaVoice}}; }
    Mod+N hotkey-overlay-title="Notificaciones" { spawn "qs" "-c" "cactus" "ipc" "call" "notifications" "toggle"; }
    Mod+D hotkey-overlay-title="Mostrar u ocultar el dock" { spawn "qs" "-c" "cactus" "ipc" "call" "dock" "toggle"; }
    Mod+S hotkey-overlay-title="Ajustes" { spawn "qs" "-c" "cactus" "ipc" "call" "panel" "toggle"; }
    Mod+A hotkey-overlay-title="Centro de control" { spawn "qs" "-c" "cactus" "ipc" "call" "notch" "toggle" "control"; }
    Mod+Escape hotkey-overlay-title="Menú de energía" { spawn "{{.CactusBin}}" "power-menu"; }
    Mod+L hotkey-overlay-title="Bloquear la pantalla" { spawn "{{.CactusBin}}" "lock"; }
    Mod+W hotkey-overlay-title="Elegir fondo de pantalla" { spawn "{{.CactusBin}}" "wallpaper" "pick"; }
    Mod+Shift+S hotkey-overlay-title="Capturar la pantalla" { spawn "{{.CactusBin}}" "capture"; }
    Mod+Shift+R hotkey-overlay-title="Grabar la pantalla o detener la grabación" { spawn "{{.CactusBin}}" "capture" "record"; }
{{- if .HasBrowser}}
    Mod+B hotkey-overlay-title="Abrir el navegador" { spawn {{args .Browser}}; }
{{- end}}
{{- if .HasFiles}}
    Mod+F hotkey-overlay-title="Abrir archivos" { spawn {{args .Files}}; }
{{- end}}
    Mod+Q repeat=false { close-window; }

    Mod+Left  { focus-column-left; }
    Mod+Down  { focus-window-down; }
    Mod+Up    { focus-window-up; }
    Mod+Right { focus-column-right; }

    Mod+Ctrl+Left  { move-column-left; }
    Mod+Ctrl+Down  { move-window-down; }
    Mod+Ctrl+Up    { move-window-up; }
    Mod+Ctrl+Right { move-column-right; }
    Mod+Ctrl+H     { move-column-left; }
    Mod+Ctrl+J     { move-window-down; }
    Mod+Ctrl+K     { move-window-up; }
    Mod+Ctrl+L     { move-column-right; }

    Mod+1 { focus-workspace 1; }
    Mod+2 { focus-workspace 2; }
    Mod+3 { focus-workspace 3; }
    Mod+4 { focus-workspace 4; }
    Mod+5 { focus-workspace 5; }
    Mod+6 { focus-workspace 6; }
    Mod+7 { focus-workspace 7; }
    Mod+8 { focus-workspace 8; }
    Mod+9 { focus-workspace 9; }
    Mod+Ctrl+1 { move-column-to-workspace 1; }
    Mod+Ctrl+2 { move-column-to-workspace 2; }
    Mod+Ctrl+3 { move-column-to-workspace 3; }
    Mod+Ctrl+4 { move-column-to-workspace 4; }
    Mod+Ctrl+5 { move-column-to-workspace 5; }
    Mod+Ctrl+6 { move-column-to-workspace 6; }
    Mod+Ctrl+7 { move-column-to-workspace 7; }
    Mod+Ctrl+8 { move-column-to-workspace 8; }
    Mod+Ctrl+9 { move-column-to-workspace 9; }

    // Mod + rueda: arriba y abajo cambian de escritorio; a los costados
    // (rueda horizontal o Mod+Shift+rueda) cambian de ventana en el mismo
    // escritorio. La espera evita saltar varios con un solo giro.
    Mod+WheelScrollDown       cooldown-ms=150 { focus-workspace-down; }
    Mod+WheelScrollUp         cooldown-ms=150 { focus-workspace-up; }
    Mod+WheelScrollRight      cooldown-ms=150 { focus-column-right; }
    Mod+WheelScrollLeft       cooldown-ms=150 { focus-column-left; }
    Mod+Shift+WheelScrollDown cooldown-ms=150 { focus-column-right; }
    Mod+Shift+WheelScrollUp   cooldown-ms=150 { focus-column-left; }

    Mod+O repeat=false { toggle-overview; }
    Mod+R { switch-preset-column-width; }
    Mod+M { maximize-column; }
    Mod+Shift+F { fullscreen-window; }
    Mod+C { center-column; }
    Mod+V { toggle-window-floating; }
    Mod+Minus { set-column-width "-10%"; }
    Mod+Equal { set-column-width "+10%"; }

    // Capturas de cactus: el selector (región, ventana o pantalla; guardar,
    // copiar o las dos), la pantalla entera al portapapeles y la ventana
    // enfocada. Sin cactushell, Impr Pant elige la región con slurp.
    Print hotkey-overlay-title="Capturar la pantalla" { spawn "{{.CactusBin}}" "capture"; }
    Shift+Print hotkey-overlay-title="Copiar la pantalla entera" { spawn "{{.CactusBin}}" "capture" "screen"; }
    Alt+Print hotkey-overlay-title="Capturar la ventana enfocada" { spawn "{{.CactusBin}}" "capture" "window"; }

    XF86AudioRaiseVolume allow-when-locked=true { spawn-sh "wpctl set-volume @DEFAULT_AUDIO_SINK@ 0.05+ -l 1.0"; }
    XF86AudioLowerVolume allow-when-locked=true { spawn-sh "wpctl set-volume @DEFAULT_AUDIO_SINK@ 0.05-"; }
    XF86AudioMute        allow-when-locked=true { spawn-sh "wpctl set-mute @DEFAULT_AUDIO_SINK@ toggle"; }
    XF86AudioMicMute     allow-when-locked=true { spawn-sh "wpctl set-mute @DEFAULT_AUDIO_SOURCE@ toggle"; }
    XF86AudioPlay        allow-when-locked=true { spawn-sh "playerctl play-pause"; }
    XF86AudioPrev        allow-when-locked=true { spawn-sh "playerctl previous"; }
    XF86AudioNext        allow-when-locked=true { spawn-sh "playerctl next"; }
    XF86MonBrightnessUp   allow-when-locked=true { spawn "{{.CactusBin}}" "osd" "brightness" "up"; }
    XF86MonBrightnessDown allow-when-locked=true { spawn "{{.CactusBin}}" "osd" "brightness" "down"; }

    Mod+Shift+E { quit; }
    Mod+Shift+P { power-off-monitors; }
}

// Monitores elegidos en el panel de control (Pantalla): resolución, tasa de
// refresco, escala, rotación, posición y VRR. Lo escribe cactus.
include "cactus-outputs.kdl"
`))

// browserCmd y filesCmd traducen la elección del instalador al comando.
var browserCmd = map[string][]string{
	"zen":     {"zen-browser"},
	"firefox": {"firefox"},
	"brave":   {"brave"},
}

var guiFilesCmd = map[string]string{"nautilus": "nautilus", "thunar": "thunar", "ski": "ski"}

// TunaAppID identifica la ventana de Tuna para la regla de ventana flotante.
const TunaAppID = "dev.cactus.tuna"

// ToolAppID identifica las ventanas de herramientas de cactus (por ejemplo,
// instalar un paquete desde el launcher), que también flotan.
const ToolAppID = "dev.cactus.tool"

// inTerminal arma el comando para abrir un programa de consola en la
// terminal elegida.
func inTerminal(term string, prog ...string) []string {
	return inTerminalApp(term, "", prog...)
}

// inTerminalApp es como inTerminal pero le pone un app-id a la ventana.
func inTerminalApp(term, appID string, prog ...string) []string {
	cmd := []string{term}
	if appID != "" {
		if term == "foot" {
			cmd = append(cmd, "--app-id="+appID)
		} else { // ghostty, kitty y alacritty
			cmd = append(cmd, "--class="+appID)
		}
	}
	if term == "ghostty" || term == "alacritty" {
		cmd = append(cmd, "-e")
	}
	return append(cmd, prog...)
}

// NiriConfig genera cactus.kdl para la selección.
func NiriConfig(e Env) (string, error) {
	kb, ok := system.KeyboardByID(first(e.chosen("keyboard")))
	if !ok {
		kb, _ = system.KeyboardByID("us")
	}
	term := first(e.chosen("terminal"))
	if term == "" {
		term = "foot"
	}
	bin := e.CactusBin
	if bin == "" {
		bin = "cactus"
	}
	d := niriData{
		XKB: kb.XKB, Variant: kb.Variant, CactusBin: bin,
		Terminal: inTerminal(term, "tmux", "new-session", "-A", "-s", TmuxSession),
		Tuna:     inTerminalApp(term, TunaAppID, bin, "tuna"),
		// Sin terminal: el notch muestra que escucha, piensa y responde.
		TunaVoice: []string{bin, "tuna", "voice"},
	}

	style, pal := theme.Current(e.themePath())
	if _, ok := theme.LoadSettings(e.themePath()); !ok && first(e.chosen("style")) != "" {
		style = theme.Style(first(e.chosen("style")))
		pal = theme.DefaultPalette(style)
	}
	switch style {
	case theme.PixelArt:
		d.Gaps, d.Ring, d.Radius, d.Accent, d.Inactive = 8, 4, 0, pal.Shell.Accent, pal.Shell.SurfaceHigh
	case theme.NeoBrutalism:
		// Ventanas como bloques: sin redondeo, borde grueso del color del texto.
		d.Gaps, d.Ring, d.Radius, d.Accent, d.Inactive = 14, 4, 0, pal.Shell.Text, pal.Shell.Outline
	case theme.Bento:
		// Tiles: más aire y esquinas más redondas.
		d.Gaps, d.Ring, d.Radius, d.Accent, d.Inactive = 16, 3, 24, pal.Shell.Accent, pal.Shell.SurfaceHighest
	default:
		d.Gaps, d.Ring, d.Radius, d.Accent, d.Inactive = 12, 3, 16, pal.Shell.Accent, pal.Shell.SurfaceHighest
	}
	if b, ok := browserCmd[first(e.chosen("browser"))]; ok {
		d.Browser, d.HasBrowser = b, true
	}
	switch f := first(e.chosen("files")); {
	case guiFilesCmd[f] != "":
		d.Files, d.HasFiles = []string{guiFilesCmd[f]}, true
	case f == "yazi":
		d.Files, d.HasFiles = inTerminal(term, "yazi"), true
	}

	var b strings.Builder
	if err := niriTemplate.Execute(&b, d); err != nil {
		return "", err
	}
	return b.String(), nil
}

// niriStep escribe cactus.kdl y lo incluye al final de config.kdl.
func niriStep(_ context.Context, e Env) ([]string, error) {
	cfg, err := NiriConfig(e)
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(e.ConfigDir, "niri")
	path := filepath.Join(dir, "cactus.kdl")
	changed, err := writeFile(path, cfg)
	if err != nil {
		return nil, err
	}
	out := done(changed, i18n.Tf("Atajos, teclado y colores en %s", e.rel(path)), i18n.Tf("%s ya estaba al día", e.rel(path)))

	// Los monitores del panel: cactus.kdl incluye este archivo, así que
	// tiene que existir aunque no haya nada guardado.
	mon := display.New(e.ConfigDir)
	if _, err := os.Stat(mon.KDLPath); os.IsNotExist(err) {
		if err := mon.WriteKDL(mon.Load()); err != nil {
			return out, err
		}
	}

	// Carpeta donde Mod+W busca los fondos de pantalla.
	walls := filepath.Join(e.Home, "Pictures", "Wallpapers")
	if _, err := os.Stat(walls); os.IsNotExist(err) {
		if err := os.MkdirAll(walls, 0o755); err != nil {
			return out, err
		}
		out = append(out, i18n.Tf("Creada %s: poné ahí tus fondos para elegirlos con Mod+W", e.rel(walls)))
	}

	main := filepath.Join(dir, "config.kdl")
	created, err := createIfMissing(main, niriConfigHeader+"\n"+niriInclude+"\n")
	if err != nil {
		return out, err
	}
	if created {
		return append(out, i18n.Tf("Creado %s", e.rel(main))), nil
	}
	// La línea que abría cactus-continue en el primer inicio ya no hace falta.
	if b, err := os.ReadFile(main); err == nil && strings.Contains(string(b), "cactus-continue") {
		var keep []string
		for _, l := range strings.Split(string(b), "\n") {
			if !strings.Contains(l, "cactus-continue") {
				keep = append(keep, l)
			}
		}
		if err := os.WriteFile(main, []byte(strings.Join(keep, "\n")), 0o644); err != nil {
			return out, err
		}
	}
	added, err := ensureLine(main, niriInclude, false)
	if err != nil {
		return out, err
	}
	if added {
		out = append(out, i18n.Tf("Incluido al final de %s: lo de cactus pisa lo que había antes", e.rel(main)))
	}
	return out, nil
}

func first(v []string) string {
	if len(v) == 0 {
		return ""
	}
	return v[0]
}
