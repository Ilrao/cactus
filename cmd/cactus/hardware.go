package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/x/term"

	"github.com/oarpy/cactus/internal/display"
	"github.com/oarpy/cactus/internal/fans"
	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/rgb"
	"github.com/oarpy/cactus/internal/theme"
)

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

func fanReader() fans.Reader {
	return fans.NewReader(filepath.Join(configDir(), "cactus", "coolercontrol.token"))
}

// fansCmd: cactus fans [status [--json]] | mode <nombre> | connect.
func fansCmd(ctx context.Context, args []string) error {
	sub := "status"
	if len(args) > 0 {
		sub, args = args[0], args[1:]
	}
	r := fanReader()
	switch sub {
	case "status":
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		st := r.Read(ctx)
		if len(args) > 0 && args[0] == "--json" {
			return printJSON(st)
		}
		if st.NeedsToken {
			fmt.Println(i18n.T("CoolerControl está corriendo, pero cactus no tiene acceso: corré cactus fans connect."))
		}
		for _, t := range st.Temps {
			fmt.Printf("%-24s %-16s %5.1f °C\n", t.Device, t.Label, t.C)
		}
		for _, f := range st.Fans {
			duty := ""
			if f.Duty >= 0 {
				duty = fmt.Sprintf(", %.0f %%", f.Duty)
			}
			fmt.Printf("%-24s %-16s %5d rpm%s\n", f.Device, f.Label, f.RPM, duty)
		}
		for _, m := range st.Modes {
			mark := " "
			if m.UID == st.ActiveMode {
				mark = "*"
			}
			fmt.Println(i18n.Tf("%s modo %s", mark, m.Name))
		}
		return nil
	case "mode":
		if len(args) != 1 {
			return i18n.New("uso: cactus fans mode <nombre del modo de CoolerControl>")
		}
		m, err := r.CC.SetMode(ctx, args[0])
		if err == fans.ErrUnauthorized {
			return i18n.Errorf("%w: corré cactus fans connect", err)
		}
		if err == nil {
			fmt.Println(i18n.Tf("Modo de ventilación: %s", m.Name))
		}
		return err
	case "connect":
		return waitBeforeClosing(fansConnect(ctx, r.CC))
	}
	return i18n.New("uso: cactus fans [status [--json] | mode <nombre> | connect]")
}

// fansConnect crea el token de acceso de cactus. Prueba primero la
// contraseña de fábrica de CoolerControl; si la cambiaste, la pide.
func fansConnect(ctx context.Context, cc *fans.CoolerControl) error {
	if !cc.Running(ctx) {
		return i18n.New("coolercontrold no está corriendo (se instala eligiendo Coolers en cactus install)")
	}
	err := cc.Connect(ctx, fans.DefaultPassword)
	if err == fans.ErrUnauthorized {
		if !term.IsTerminal(os.Stdin.Fd()) {
			return i18n.New("la contraseña de CoolerControl no es la de fábrica: corré cactus fans connect en una terminal")
		}
		fmt.Print(i18n.T("Contraseña de CoolerControl: "))
		pass, rerr := term.ReadPassword(os.Stdin.Fd())
		fmt.Println()
		if rerr != nil {
			return rerr
		}
		err = cc.Connect(ctx, string(pass))
	}
	if err == nil {
		fmt.Println(i18n.T("Listo: cactus ya puede leer y cambiar los coolers."))
	}
	return err
}

func rgbPath() string {
	return filepath.Join(configDir(), "cactus", "rgb.toml")
}

func themeAccent() string {
	_, p := theme.Current(themePath())
	return strings.TrimPrefix(p.Shell.Accent, "#")
}

// rgbCmd: cactus rgb status [--json] | set <efecto> [color] | theme | restore.
func rgbCmd(ctx context.Context, args []string) error {
	sub := "status"
	if len(args) > 0 {
		sub, args = args[0], args[1:]
	}
	s := rgb.Load(rgbPath())
	apply := func(s rgb.Settings) error {
		if s.FollowTheme {
			s.Color = themeAccent()
		}
		if err := rgb.Save(rgbPath(), s); err != nil {
			return err
		}
		if !rgb.Installed() {
			return i18n.New("falta OpenRGB (se instala eligiendo RGB en cactus install)")
		}
		warnings, err := rgb.Apply(ctx, rgb.OpenRGB, s)
		for _, w := range warnings {
			fmt.Fprintln(os.Stderr, w)
		}
		return err
	}
	switch sub {
	case "status":
		out := struct {
			Installed bool     `json:"installed"`
			Devices   []string `json:"devices"`
			Error     string   `json:"error,omitempty"`
			rgb.Settings
		}{Installed: rgb.Installed(), Devices: []string{}, Settings: s}
		if out.FollowTheme {
			out.Color = themeAccent()
		}
		if out.Installed {
			ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
			defer cancel()
			devs, err := rgb.Devices(ctx, rgb.OpenRGB)
			out.Devices = devs
			if err != nil {
				out.Error = err.Error()
			}
		}
		if len(args) > 0 && args[0] == "--json" {
			return printJSON(out)
		}
		fmt.Println(i18n.Tf("Efecto: %s, color: #%s, sigue el tema: %t", out.Effect, out.Color, out.FollowTheme))
		for _, d := range out.Devices {
			fmt.Println("  " + d)
		}
		return nil
	case "set":
		if len(args) < 1 {
			return i18n.New("uso: cactus rgb set static|breathing|spectrum|off [RRGGBB]")
		}
		s.Effect = rgb.Effect(args[0])
		if len(args) > 1 {
			c, err := rgb.NormalizeColor(args[1])
			if err != nil {
				return err
			}
			s.Color, s.FollowTheme = c, false
		}
		return apply(s)
	case "theme":
		s.FollowTheme = true
		if s.Effect == rgb.Off || s.Effect == rgb.Spectrum {
			s.Effect = rgb.Static
		}
		return apply(s)
	case "restore":
		if !rgb.Installed() {
			return nil // sin OpenRGB no hay nada que restaurar
		}
		return apply(s)
	}
	return i18n.New("uso: cactus rgb [status [--json] | set <efecto> [color] | theme | restore]")
}

// displayCmd: cactus display [status [--json]] | set <monitor> <opción> <valor> | reset <monitor>.
func displayCmd(ctx context.Context, args []string) error {
	sub := "status"
	if len(args) > 0 {
		sub, args = args[0], args[1:]
	}
	m := display.New(configDir())
	switch sub {
	case "status":
		outs, err := m.Status(ctx)
		if err != nil {
			return err
		}
		if len(args) > 0 && args[0] == "--json" {
			return printJSON(outs)
		}
		for _, o := range outs {
			state := i18n.T("apagado")
			if o.Current >= 0 {
				state = o.CurrentMode + " Hz"
				if o.Logical != nil {
					state += i18n.Tf(", escala %g, en %d,%d", o.Logical.Scale, o.Logical.X, o.Logical.Y)
				}
			}
			fmt.Printf("%s (%s): %s\n", o.Name, o.Title, state)
			if o.VRRSupported {
				fmt.Printf("  VRR: %t\n", o.VRREnabled)
			}
			if o.HDR.Supported {
				fmt.Println(i18n.Tf("  HDR: %s (Niri todavía no lo usa)", strings.Join(o.HDR.Formats, ", ")))
			}
			if o.Overridden {
				fmt.Println("  " + i18n.T("config.kdl ya configura este monitor y tiene prioridad"))
			}
		}
		return nil
	case "set":
		if len(args) != 3 {
			return i18n.New("uso: cactus display set <monitor> mode|scale|transform|vrr|bpc|position|power <valor>")
		}
		return m.Set(ctx, args[0], args[1], args[2])
	case "reset":
		if len(args) != 1 {
			return i18n.New("uso: cactus display reset <monitor>")
		}
		return m.Reset(args[0])
	}
	return i18n.New("uso: cactus display [status [--json] | set <monitor> <opción> <valor> | reset <monitor>]")
}
