// Command cactus es el CLI central del proyecto.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Ilrao/cactus/internal/desktop"
	"github.com/Ilrao/cactus/internal/distro"
	"github.com/Ilrao/cactus/internal/fresh"
	"github.com/Ilrao/cactus/internal/hardware"
	"github.com/Ilrao/cactus/internal/plan"
	"github.com/Ilrao/cactus/internal/setup"
	"github.com/Ilrao/cactus/internal/snapshot"
	"github.com/Ilrao/cactus/internal/system"
	"github.com/Ilrao/cactus/internal/theme"
	"github.com/Ilrao/cactus/internal/tui"
	"github.com/Ilrao/cactus/internal/wayland"
	tea "github.com/charmbracelet/bubbletea"
)

var version = "dev"

const usage = `cactus: capa de escritorio para Arch y CachyOS

Uso:
  cactus doctor               Revisa la distro, la sesión Wayland y las dependencias
  cactus install [--dry-run]  Abre el instalador; con --dry-run solo muestra qué instalaría
                              Desde el ISO de Arch hace una instalación limpia (disco, usuario…);
                              con --fresh se puede ver ese modo en cualquier lado junto a --dry-run
  cactus setup                Vuelve a aplicar la configuración (shell, Wayland, tema)
  cactus themes               Lista los estilos de tema disponibles
  cactus pkg search <texto>   Busca paquetes en los repos oficiales y en AUR
  cactus pkg install <paq>    Instala un paquete (con pkexec; los de AUR con paru o yay)
  cactus snapshot list        Muestra los snapshots del sistema
  cactus snapshot create [d]  Saca un snapshot ahora, con una descripción opcional
  cactus snapshot undo <n>    Deshace los cambios del snapshot n
  cactus power-menu           Menú de energía (Mod+Esc)
  cactus lock                 Bloquea la pantalla (Mod+L)
  cactus wallpaper pick       Elige el fondo de pantalla (Mod+W)
  cactus wallpaper restore    Vuelve a poner el último fondo elegido
  cactus wallpaper set <img>  Pone una imagen de fondo
  cactus tuna [pedido]        Habla con Tuna; sin pedido abre una conversación (Mod+T)
  cactus tuna chat [pedido]   Responde el pedido y sigue la conversación
  cactus tuna voice           Escucha un pedido por el micrófono y responde en voz alta (Mod+Shift+T)
  cactus tuna say <texto>     Lee un texto con la voz de Tuna
  cactus tuna wake on|off     Prende o apaga la palabra de activación "Tuna"
  cactus tuna listen          Escucha "Tuna" (lo corre el servicio cactus-tuna-listen)
  cactus display [status]     Monitores: modo, escala, VRR, HDR
  cactus display set <m> <o> <v>  Cambia y guarda mode (2560x1440@143.998), scale, transform,
                              vrr (on, on-demand, off), bpc, position (X,Y o auto) o power (on/off)
  cactus display reset <m>    Deja que Niri vuelva a decidir para ese monitor
  cactus fans [status]        Temperaturas y ventiladores (CoolerControl o sensores del kernel)
  cactus fans mode <nombre>   Activa un modo de ventilación de CoolerControl
  cactus fans connect         Le da acceso a cactus a CoolerControl
  cactus rgb [status]         Luces RGB (OpenRGB) y lo elegido
  cactus rgb set <efecto> [c] Efecto static, breathing, spectrum u off, con color RRGGBB
  cactus rgb theme            Las luces siguen el color del tema
  cactus rgb restore          Vuelve a aplicar lo elegido (al iniciar la sesión)
  cactus version              Muestra la versión
`

func main() {
	if len(os.Args) < 2 {
		fmt.Print(usage)
		os.Exit(2)
	}

	var err error
	switch os.Args[1] {
	case "doctor":
		err = doctor()
	case "install":
		err = install(context.Background(), os.Args[2:])
	case "setup":
		err = runSetup(context.Background())
	case "power-menu":
		err = desktop.PowerMenu(context.Background(), currentPalette())
	case "lock":
		err = desktop.Lock(context.Background(), currentPalette())
	case "wallpaper":
		err = wallpaper(context.Background(), os.Args[2:])
	case "pkg":
		err = pkgCmd(context.Background(), os.Args[2:])
	case "snapshot":
		err = snapshotCmd(context.Background(), os.Args[2:])
	case "themes":
		for _, s := range theme.Styles {
			fmt.Println(s)
		}
	case "display":
		err = displayCmd(context.Background(), os.Args[2:])
	case "fans":
		err = fansCmd(context.Background(), os.Args[2:])
	case "rgb":
		err = rgbCmd(context.Background(), os.Args[2:])
	case "tuna":
		err = runTuna(context.Background(), os.Args[2:])
	case "version", "--version", "-v":
		fmt.Println(version)
	case "help", "--help", "-h":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "comando desconocido: %s\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "cactus:", err)
		os.Exit(1)
	}
}

func doctor() error {
	info, err := distro.Detect()
	if err != nil {
		return err
	}
	check("Distro soportada: "+info.Name, info.Supported)
	check("Sesión Wayland", wayland.Session())
	for _, bin := range []string{"pkexec", "niri", "git"} {
		_, err := exec.LookPath(bin)
		check(bin+" instalado", err == nil)
	}
	helper := plan.AURHelper()
	check("Ayudante de AUR (paru o yay)", helper != "")
	return nil
}

func install(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("install", flag.ContinueOnError)
	dryRun := fs.Bool("dry-run", false, "mostrar qué se instalaría sin instalar nada")
	forceFresh := fs.Bool("fresh", false, "mostrar la instalación limpia aunque no se esté en el ISO (solo con --dry-run)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *forceFresh && !*dryRun {
		return fmt.Errorf("--fresh solo se puede usar con --dry-run; la instalación limpia real se hace desde el ISO de Arch")
	}
	if system.LiveISO() || *forceFresh {
		return installFresh(ctx, *dryRun)
	}

	info, err := distro.Detect()
	if err != nil {
		return err
	}
	if !info.Supported && !*dryRun {
		return fmt.Errorf("%s todavía no está soportada; por ahora: Arch Linux y CachyOS (podés probar la TUI con --dry-run)", info.Name)
	}
	if os.Geteuid() == 0 && !*dryRun {
		return fmt.Errorf("no ejecutes el instalador como root ni con sudo: cuando hace falta, cactus pide permiso con pkexec")
	}

	gpus := hardware.GPUs()
	dm := setup.CurrentDisplayManager()
	build := func(s plan.Selection) plan.Plan {
		p := plan.Build(s, info, gpus)
		_, notes := setup.RootScript(s, dm)
		p.Notes = append(p.Notes, notes...)
		return p
	}

	// Si viene de una instalación limpia, arranca con lo que se eligió ahí.
	initial := plan.Defaults()
	if path, err := selectionPath(); err == nil {
		if saved, err := plan.Load(path); err == nil {
			initial = saved
		}
	}

	res, err := runTUI(tui.New(info, initial, build, tui.Options{}))
	if err != nil || !res.Confirmed {
		return err
	}

	p := build(res.Selection)
	printPlan(p)
	if *dryRun {
		fmt.Println("\nDespués de instalar se configuraría:")
		for _, st := range setup.Steps {
			fmt.Println("  -", st.Name)
		}
		fmt.Println("\nModo de prueba: no se instaló nada.")
		return nil
	}

	rootScript, _ := setup.RootScript(res.Selection, dm)
	if err := plan.Execute(ctx, p, rootScript, os.Stdout); err != nil {
		return err
	}
	if path, err := selectionPath(); err == nil {
		if err := plan.Save(res.Selection, path); err == nil {
			fmt.Println("Tu selección quedó guardada en", path)
		}
	}
	if err := configure(ctx, res.Selection); err != nil {
		return err
	}
	fmt.Println("\nListo. Cerrá sesión y entrá a Niri para usar cactus.")
	return nil
}

func runTUI(m tui.Model) (tui.Result, error) {
	final, err := tea.NewProgram(m, tea.WithAltScreen()).Run()
	if err != nil {
		return tui.Result{}, err
	}
	res := final.(tui.Model).Result()
	if !res.Confirmed {
		fmt.Println("Instalación cancelada. No se cambió nada.")
	}
	return res, nil
}

// installFresh es la instalación limpia desde el ISO de Arch.
func installFresh(ctx context.Context, dryRun bool) error {
	if !dryRun {
		if os.Geteuid() != 0 {
			return fmt.Errorf("la instalación limpia corre como root desde el ISO de Arch")
		}
		if !system.UEFI() {
			return fmt.Errorf("esta máquina arrancó en modo BIOS: cactus necesita UEFI")
		}
	}
	disks, err := system.Disks(system.BootDevice())
	if err != nil && !dryRun {
		return err
	}
	if len(disks) == 0 && dryRun {
		disks = []system.Disk{{Path: "/dev/ejemplo", Model: "Disco de ejemplo", SizeBytes: 512e9, SectorSize: 512, Transport: "nvme"}}
	}
	if len(disks) == 0 {
		return fmt.Errorf("no se encontró ningún disco de al menos %d GB", system.MinDiskBytes/1_000_000_000)
	}

	info := distro.Info{ID: "arch", Name: "Arch Linux", Family: distro.FamilyArch, Supported: true}
	gpus := hardware.GPUs()
	build := func(s plan.Selection) plan.Plan {
		p := plan.Build(s, info, gpus)
		if len(p.AUR) > 0 {
			p.Notes = append(p.Notes, "Los paquetes de AUR se instalan en el primer inicio con cactus-continue.")
		}
		return p
	}

	res, err := runTUI(tui.New(info, plan.Defaults(), build, tui.Options{Fresh: true, Disks: disks, Timezones: system.Timezones()}))
	if err != nil || !res.Confirmed {
		return err
	}

	p := build(res.Selection)
	rootScript, _ := setup.RootScript(res.Selection, "")
	in, err := fresh.Input(res.Selection, res.Password, p, disks, rootScript)
	if err != nil {
		return err
	}
	cfgPath, credsPath, cleanup, err := fresh.Files(in)
	if err != nil {
		return err
	}
	defer cleanup()

	if dryRun {
		b, _ := os.ReadFile(cfgPath)
		fmt.Printf("Configuración para archinstall:\n%s\n", b)
		fmt.Println("\nLas credenciales van en un archivo aparte, con permisos 600, que se borra al terminar.")
		fmt.Println("Modo de prueba: no se tocó ningún disco.")
		return nil
	}

	if err := fresh.Run(ctx, cfgPath, credsPath); err != nil {
		return fmt.Errorf("archinstall falló: %w", err)
	}
	fmt.Println("\nArch Linux quedó instalado. Reiniciá, entrá con tu usuario y ejecutá cactus-continue para terminar.")
	return nil
}

func selectionPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "cactus", "selection.json"), nil
}

// runSetup vuelve a aplicar la configuración con la selección guardada.
func runSetup(ctx context.Context) error {
	if os.Geteuid() == 0 {
		return fmt.Errorf("no ejecutes cactus setup como root: configura tu usuario, no el de root")
	}
	path, err := selectionPath()
	if err != nil {
		return err
	}
	sel, err := plan.Load(path)
	if err != nil {
		return fmt.Errorf("no hay una selección guardada (%v); corré cactus install primero", err)
	}
	return configure(ctx, sel)
}

func configure(ctx context.Context, sel plan.Selection) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	env := setup.SystemEnv(home)
	env.Sel = sel
	fmt.Println("\nConfigurando…")
	failed := 0
	for _, r := range setup.Run(ctx, env) {
		if r.Err != nil {
			failed++
			fmt.Printf("  ✗ %s: %v\n", r.Step, r.Err)
			continue
		}
		for _, a := range r.Actions {
			fmt.Printf("  ✓ %s: %s\n", r.Step, a)
		}
	}
	if failed > 0 {
		msg := fmt.Sprintf("%d pasos fallaron", failed)
		if failed == 1 {
			msg = "1 paso falló"
		}
		fmt.Printf("\n%s. Cuando lo resuelvas, corré cactus setup para reintentar.\n", msg)
	}
	return nil
}

func snapshotCmd(ctx context.Context, args []string) error {
	switch {
	case len(args) == 1 && args[0] == "list":
		return snapshot.List(ctx)
	case len(args) >= 1 && args[0] == "create":
		desc := strings.Join(args[1:], " ")
		if desc == "" {
			desc = "Snapshot a mano"
		}
		return snapshot.Create(ctx, desc)
	case len(args) == 2 && args[0] == "undo":
		return snapshot.Undo(ctx, args[1])
	}
	return fmt.Errorf("uso: cactus snapshot list | create [descripción] | undo <número>")
}

func configDir() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return filepath.Join(os.Getenv("HOME"), ".config")
	}
	return dir
}

func currentPalette() string {
	_, p := theme.Current(filepath.Join(configDir(), "cactus", "theme.toml"))
	return p.Name
}

func wallpaper(ctx context.Context, args []string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	w := desktop.Wallpapers{
		Dir:   filepath.Join(home, "Pictures", "Wallpapers"),
		State: filepath.Join(configDir(), "cactus", "wallpaper"),
	}
	switch {
	case len(args) == 1 && args[0] == "pick":
		return w.Pick(ctx)
	case len(args) == 1 && args[0] == "restore":
		return w.Restore()
	case len(args) == 2 && args[0] == "set":
		abs, err := filepath.Abs(args[1])
		if err != nil {
			return err
		}
		return w.Set(abs)
	}
	return fmt.Errorf("uso: cactus wallpaper pick | restore | set <imagen>")
}

func printPlan(p plan.Plan) {
	fmt.Println("Estilo:", p.Style)
	fmt.Printf("Repos oficiales (%d): %s\n", len(p.Repo), strings.Join(p.Repo, " "))
	if len(p.AUR) > 0 {
		fmt.Printf("AUR (%d): %s\n", len(p.AUR), strings.Join(p.AUR, " "))
	}
	for _, n := range p.Notes {
		fmt.Println("Aviso:", n)
	}
}

func check(label string, ok bool) {
	mark := "falta"
	if ok {
		mark = "ok"
	}
	fmt.Printf("[%5s] %s\n", mark, label)
}
