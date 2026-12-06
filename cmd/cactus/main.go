// Command cactus es el CLI central del proyecto.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/oarpy/cactus/internal/desktop"
	"github.com/oarpy/cactus/internal/distro"
	"github.com/oarpy/cactus/internal/fresh"
	"github.com/oarpy/cactus/internal/hardware"
	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/plan"
	"github.com/oarpy/cactus/internal/progress"
	"github.com/oarpy/cactus/internal/setup"
	"github.com/oarpy/cactus/internal/snapshot"
	"github.com/oarpy/cactus/internal/system"
	"github.com/oarpy/cactus/internal/theme"
	"github.com/oarpy/cactus/internal/tui"
	"github.com/oarpy/cactus/internal/wayland"
)

var version = "dev"

// usage es la ayuda de cactus, en el idioma elegido.
func usage() string {
	return i18n.T(`cactus: capa de escritorio para Arch y CachyOS

Uso:
  cactus doctor               Revisa la distro, la sesión Wayland y las dependencias
  cactus install [--dry-run]  Abre el instalador; con --dry-run solo muestra qué instalaría
                              Desde el ISO de Arch hace una instalación limpia (disco, usuario…);
                              con --fresh se puede ver ese modo en cualquier lado junto a --dry-run
  cactus setup                Vuelve a aplicar la configuración (shell, Wayland, tema)
  cactus update [--ref <rama>] [--greeter]  Baja la última versión, la compila y la aplica
                              (--greeter también la pasa a la pantalla de inicio)
  cactus finish --user <u>    Termina la instalación limpia dentro del sistema nuevo (root)
  cactus shell                Corre cactushell y guarda su registro (lo usa Niri)
  cactus theme [list]         Estilos y paletas, y el tema actual
  cactus theme set [--style s] [--palette p]  Cambia el tema y lo aplica (shell, Niri,
                              terminal, apps GTK y luces; --terminal/--apps/--rgb on|off)
  cactus pkg search <texto>   Busca paquetes en los repos oficiales y en AUR
  cactus pkg install <paq>    Instala un paquete (con pkexec; los de AUR con paru o yay)
  cactus snapshot list        Muestra los snapshots del sistema
  cactus snapshot create [d]  Saca un snapshot ahora, con una descripción opcional
  cactus snapshot undo <n>    Deshace los cambios del snapshot n
  cactus greeter update       Pasa tu tema a la pantalla de inicio (pide la contraseña)
  cactus power-menu           Menú de energía (Mod+Esc)
  cactus lock                 Bloquea la pantalla (Mod+L)
  cactus wallpaper pick       Elige el fondo de pantalla (Mod+W)
  cactus wallpaper list       Los fondos propios de cactus y los de ~/Pictures/Wallpapers
  cactus wallpaper restore    Vuelve a poner el último fondo elegido
  cactus wallpaper set <img>  Pone una imagen de fondo
  cactus tuna [pedido]        Habla con Tuna; sin pedido abre una conversación (Mod+T)
  cactus tuna chat [pedido]   Responde el pedido y sigue la conversación
  cactus tuna ask --json <p>  Responde un pedido en líneas JSON (lo usa el launcher)
  cactus tuna undo            Deshace los cambios como root del último pedido de Tuna
  cactus tuna voice           Escucha un pedido por el micrófono y responde en voz alta (Ctrl+Espacio)
  cactus tuna say <texto>     Lee un texto con la voz de Tuna
  cactus tuna voice list|set|style  Elige la voz de Tuna y cómo habla
  cactus tuna voice record|train <nombre>  Graba y entrena una voz propia
  cactus tuna wake on|off     Prende o apaga la palabra de activación "Tuna"
  cactus tuna listen          Escucha "Tuna" (lo corre el servicio cactus-tuna-listen)
  cactus tuna warm            Carga el modelo local en la GPU (lo corre Niri al iniciar)
  cactus agents [list]        Agentes de código (Claude Code, Codex, Gemini…) y si tienen el kit
  cactus agents apply [ag…]   Instala o actualiza el kit de cactus (orquestador, skills,
                              subagentes y memoria con Engram) en los agentes instalados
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
  cactus capture              Abre el selector de capturas: región, ventana o pantalla (Impr Pant)
  cactus capture record       Graba la pantalla, o detiene la grabación en curso (Mod+Shift+R)
  cactus capture screen|window  Captura la pantalla (Shift+Impr Pant) o la ventana enfocada (Alt+Impr Pant)
  cactus capture set <c> <v>  Cambia action, image_dir, image_format, editor, video_dir,
                              video_format, fps o audio (capture.toml)
  cactus osd brightness up|down  Cambia el brillo y lo muestra en la shell (teclas de brillo)
  cactus osd watch-capslock   Avisa cada vez que cambia Bloq Mayús (lo usa la shell)
  cactus weather [--json] [--lang l] [lugar]  El clima (de wttr.in; sin lugar, el de tu IP)
  cactus version              Muestra la versión
`)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Print(usage())
		os.Exit(2)
	}

	var err error
	switch os.Args[1] {
	case "doctor":
		err = doctor()
	case "install":
		err = install(context.Background(), os.Args[2:])
	case "setup":
		err = runSetup(context.Background(), os.Args[2:])
	case "finish":
		err = finishCmd(context.Background(), os.Args[2:])
	case "update":
		err = updateCmd(context.Background(), os.Args[2:])
	case "shell":
		err = shellCmd(context.Background(), os.Args[2:])
	case "greeter":
		err = greeterCmd(context.Background(), os.Args[2:])
	case "power-menu":
		err = desktop.PowerMenu(context.Background(), currentPalette())
	case "lock":
		err = desktop.Lock(context.Background(), currentPalette())
	case "wallpaper":
		err = wallpaperCmd(context.Background(), os.Args[2:])
	case "pkg":
		err = pkgCmd(context.Background(), os.Args[2:])
	case "snapshot":
		err = snapshotCmd(context.Background(), os.Args[2:])
	case "theme", "themes":
		err = themeCmd(context.Background(), os.Args[2:])
	case "display":
		err = displayCmd(context.Background(), os.Args[2:])
	case "fans":
		err = fansCmd(context.Background(), os.Args[2:])
	case "rgb":
		err = rgbCmd(context.Background(), os.Args[2:])
	case "osd":
		err = osdCmd(context.Background(), os.Args[2:])
	case "capture":
		err = captureCmd(context.Background(), os.Args[2:])
	case "weather":
		err = weatherCmd(context.Background(), os.Args[2:])
	case "agents":
		err = agentsCmd(context.Background(), os.Args[2:])
	case "tuna":
		err = runTuna(context.Background(), os.Args[2:])
	case "version", "--version", "-v":
		fmt.Println(version)
	case "help", "--help", "-h":
		fmt.Print(usage())
	default:
		fmt.Fprint(os.Stderr, i18n.Tf("comando desconocido: %s\n\n%s", os.Args[1], usage()))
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
	check(i18n.Tf("Distro soportada: %s", info.Name), info.Supported)
	check(i18n.T("Sesión Wayland"), wayland.Session())
	for _, bin := range []string{"pkexec", "niri", "git"} {
		_, err := exec.LookPath(bin)
		check(i18n.Tf("%s instalado", bin), err == nil)
	}
	_, err = exec.LookPath("makepkg")
	check(i18n.T("makepkg (para AUR)"), err == nil)
	helper := plan.AURHelper()
	check(i18n.T("Ayudante de AUR para el launcher (paru o yay)"), helper != "")
	return nil
}

func install(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("install", flag.ContinueOnError)
	dryRun := fs.Bool("dry-run", false, i18n.T("mostrar qué se instalaría sin instalar nada"))
	forceFresh := fs.Bool("fresh", false, i18n.T("mostrar la instalación limpia aunque no se esté en el ISO (solo con --dry-run)"))
	verbose := fs.Bool("verbose", false, i18n.T("mostrar todo lo que imprimen los comandos en vez del cactus con el porcentaje"))
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *forceFresh && !*dryRun {
		return i18n.New("--fresh solo se puede usar con --dry-run; la instalación limpia real se hace desde el ISO de Arch")
	}
	if system.LiveISO() || *forceFresh {
		return installFresh(ctx, *dryRun, *verbose)
	}

	info, err := distro.Detect()
	if err != nil {
		return err
	}
	if !info.Supported && !*dryRun {
		return i18n.Errorf("%s todavía no está soportada; por ahora: Arch Linux y CachyOS (podés probar la TUI con --dry-run)", info.Name)
	}
	if os.Geteuid() == 0 && !*dryRun {
		return i18n.New("no ejecutes el instalador como root ni con sudo: cuando hace falta, cactus pide permiso con pkexec")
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
		fmt.Println("\n" + i18n.T("Después de instalar se configuraría:"))
		for _, st := range setup.Steps {
			fmt.Println("  -", i18n.T(st.Name))
		}
		fmt.Println("\n" + i18n.T("Modo de prueba: no se instaló nada."))
		return nil
	}

	rootScript, _ := setup.RootScript(res.Selection, dm)
	if u, err := user.Current(); err == nil {
		if sh := setup.ShellScript(res.Selection, u.Username); sh != "" {
			rootScript += "\n" + sh
		}
		if exe, err := os.Executable(); err == nil {
			if gs := setup.GreeterScript(res.Selection, exe, u.Username); gs != "" {
				rootScript += "\n" + gs
			}
		}
	}
	var reports []setup.Report
	tr := progress.Existing(len(p.Repo), len(p.AUR), len(p.Local), len(setup.Steps))
	err = runWithProgress(first(res.Selection["style"]), i18n.T("Instalando cactus"), tr, *verbose, func(out io.Writer, release func()) error {
		if err := plan.Execute(ctx, p, rootScript, out, plan.Options{BeforeAuth: release}); err != nil {
			return err
		}
		if path, err := selectionPath(); err == nil {
			if err := plan.Save(res.Selection, path); err == nil {
				fmt.Fprintln(out, i18n.Tf("Tu selección quedó guardada en %s", path))
			}
		}
		reports, err = configureTo(ctx, res.Selection, out)
		return err
	})
	if err != nil {
		return err
	}
	printFailures(reports)
	fmt.Println("\n" + i18n.T("Listo. Cerrá sesión y entrá a Niri para usar cactus."))
	return nil
}

func first(v []string) string {
	if len(v) == 0 {
		return ""
	}
	return v[0]
}

func runTUI(m tui.Model) (tui.Result, error) {
	final, err := tea.NewProgram(m, tea.WithAltScreen()).Run()
	if err != nil {
		return tui.Result{}, err
	}
	res := final.(tui.Model).Result()
	if !res.Confirmed {
		fmt.Println(i18n.T("Instalación cancelada. No se cambió nada."))
	}
	return res, nil
}

// installFresh es la instalación limpia desde el ISO de Arch.
func installFresh(ctx context.Context, dryRun, verbose bool) error {
	if !dryRun {
		if os.Geteuid() != 0 {
			return i18n.New("la instalación limpia corre como root desde el ISO de Arch")
		}
		if !system.UEFI() {
			return i18n.New("esta máquina arrancó en modo BIOS: cactus necesita UEFI")
		}
		release, _ := os.ReadFile("/proc/sys/kernel/osrelease")
		modprobe := func(name string) error { return exec.Command("modprobe", name).Run() }
		if err := system.KernelModules("/usr/lib/modules", strings.TrimSpace(string(release)), modprobe); err != nil {
			return err
		}
		// Antes del instalador, para no enterarse después de completarlo.
		if err := fresh.EnsureArchinstall(ctx, os.Stdout); err != nil {
			return err
		}
	}
	disks, err := system.Disks(system.BootDevice())
	if err != nil && !dryRun {
		return err
	}
	if len(disks) == 0 && dryRun {
		disks = []system.Disk{{Path: "/dev/ejemplo", Model: i18n.T("Disco de ejemplo"), SizeBytes: 512e9, SectorSize: 512, Transport: "nvme"}}
	}
	if len(disks) == 0 {
		return i18n.Errorf("no se encontró ningún disco de al menos %d GB", system.MinDiskBytes/1_000_000_000)
	}

	// Desde el ISO de CachyOS se instala CachyOS (sus repositorios, llaves y
	// kernel). Los drivers de video los pone cactus en los dos casos: chwd
	// instala drivers de X11 en algunos perfiles. Por eso el plan se arma
	// como para Arch (ID "arch"), aunque se muestre "CachyOS".
	cachy := false
	if d, err := distro.Detect(); err == nil && d.ID == "cachyos" && !dryRun {
		cachy = true
	}
	info := distro.Info{ID: "arch", Name: "Arch Linux", Family: distro.FamilyArch, Supported: true}
	if cachy {
		info.Name = "CachyOS"
	}
	gpus := hardware.GPUs()
	build := func(s plan.Selection) plan.Plan {
		p := plan.Build(s, info, gpus)
		if len(p.AUR) > 0 {
			p.Notes = append(p.Notes, i18n.T("Los paquetes de AUR se instalan en el primer inicio con cactus-continue."))
		}
		return p
	}

	res, err := runTUI(tui.New(info, plan.Defaults(), build, tui.Options{Fresh: true, Disks: disks, Timezones: system.Timezones()}))
	if err != nil || !res.Confirmed {
		return err
	}

	p := build(res.Selection)
	rootScript, _ := setup.RootScript(res.Selection, "")
	if sh := setup.ShellScript(res.Selection, first(res.Selection["username"])); sh != "" {
		rootScript += "\n" + sh
	}
	if cachy {
		// pacman.conf del sistema nuevo, con los repositorios optimizados
		// para este procesador (archinstall lo usa y lo copia).
		level, err := fresh.PrepareCachyOS()
		if err != nil {
			return i18n.Errorf("no se pudieron preparar los repositorios de CachyOS: %w", err)
		}
		if level != "" {
			fmt.Println(i18n.Tf("Repositorios de CachyOS optimizados para tu procesador: %s", level))
		}
	}
	in, err := fresh.Input(res.Selection, res.Password, p, disks, rootScript)
	if err != nil {
		return err
	}
	if cachy {
		in.Kernels = []string{fresh.CachyKernel}
		in.Packages = mergePackages(in.Packages, fresh.CachyPackages, fresh.HostRepoPackages())
		in.PostInstall = append([]string{fresh.CachyPostInstall}, in.PostInstall...)
	}
	cfgPath, credsPath, cleanup, err := fresh.Files(in)
	if err != nil {
		return err
	}
	defer cleanup()

	if dryRun {
		b, _ := os.ReadFile(cfgPath)
		fmt.Print(i18n.Tf("Configuración para archinstall:\n%s\n", b))
		fmt.Println("\n" + i18n.T("Las credenciales van en un archivo aparte, con permisos 600, que se borra al terminar."))
		fmt.Println(i18n.T("Modo de prueba: no se tocó ningún disco."))
		return nil
	}

	title := i18n.T("Instalando Arch Linux")
	if cachy {
		title = i18n.T("Instalando CachyOS")
	}
	var finished error
	err = runWithProgress(first(res.Selection["style"]), title, progress.Fresh(), verbose, func(out io.Writer, _ func()) error {
		fmt.Fprintln(out, progress.Marker+" phase archinstall")
		if err := fresh.Run(ctx, cfgPath, credsPath, out); err != nil {
			return i18n.Errorf("archinstall falló: %w (más detalle en /var/log/archinstall/install.log)", err)
		}
		// Sigue adentro del sistema nuevo: AUR, configuración y pantalla de
		// inicio, para que al reiniciar ya esté todo listo.
		finished = fresh.Finish(ctx, fresh.FinishOptions{User: first(res.Selection["username"]), Checkout: checkoutDir()}, out)
		return nil
	})
	if err != nil {
		return err
	}
	if finished != nil {
		fmt.Println("\n" + i18n.Tf("%s quedó instalado, pero cactus no terminó: %s.", info.Name, finished.Error()))
		fmt.Println(i18n.T("Reiniciá y entrá con tu usuario: cactus-continue lo termina al abrir Niri."))
		return nil
	}
	fmt.Println("\n" + i18n.Tf("%s y cactus quedaron instalados y configurados. Reiniciá y entrá con tu usuario.", info.Name))
	return nil
}

// mergePackages junta listas de paquetes sin repetir, ordenadas.
func mergePackages(lists ...[]string) []string {
	seen := map[string]bool{}
	var out []string
	for _, l := range lists {
		for _, p := range l {
			if p != "" && !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	sort.Strings(out)
	return out
}

func selectionPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "cactus", "selection.json"), nil
}

// runSetup vuelve a aplicar la configuración con la selección guardada.
func runSetup(ctx context.Context, args []string) error {
	if os.Geteuid() == 0 {
		return i18n.New("no ejecutes cactus setup como root: configura tu usuario, no el de root")
	}
	// --pending: solo si cactus finish dejó la marca (instalación limpia
	// terminada antes de reiniciar). Lo corre Niri al iniciar, sin terminal:
	// completa lo que necesita la sesión abierta, y deja el registro.
	pending := len(args) > 0 && args[0] == "--pending"
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	if pending {
		if _, err := os.Stat(setupPendingPath(home)); err != nil {
			return nil
		}
	}
	path, err := selectionPath()
	if err != nil {
		return err
	}
	sel, err := plan.Load(path)
	if err != nil {
		return i18n.Errorf("no hay una selección guardada (%v); corré cactus install primero", err)
	}
	if !pending {
		return configure(ctx, sel)
	}
	logPath := filepath.Join(filepath.Dir(setupPendingPath(home)), "setup-pending.log")
	log, err := os.Create(logPath)
	if err != nil {
		return err
	}
	defer log.Close()
	reports, err := configureTo(ctx, sel, log)
	if err != nil {
		return err
	}
	printFailuresTo(log, reports)
	// Si cactushell no llegó a arrancar (por ejemplo, porque faltaba algo
	// que este setup acaba de dejar), se abre ahora.
	if err := shellCmd(ctx, []string{"--restart-if-down"}); err != nil {
		fmt.Fprintln(log, i18n.Tf("No se pudo abrir cactushell: %v", err))
	}
	return os.Remove(setupPendingPath(home))
}

func configure(ctx context.Context, sel plan.Selection) error {
	fmt.Println("\n" + i18n.T("Configurando…"))
	reports, err := configureTo(ctx, sel, os.Stdout)
	if err != nil {
		return err
	}
	printFailures(reports)
	return nil
}

// configureTo aplica la configuración del usuario escribiendo en out lo
// que hace cada paso (con avisos para la pantalla de progreso).
func configureTo(ctx context.Context, sel plan.Selection, out io.Writer) ([]setup.Report, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	env := setup.SystemEnvTo(home, out)
	env.Sel = sel
	// chsh pide la contraseña: en la instalación, la shell ya la cambió el
	// paso de root. Si no se pudo, se avisa en vez de quedar esperando.
	env.ChangeShell = func(_ context.Context, path string) error {
		return i18n.Errorf("cambiala con: chsh -s %s", path)
	}
	fmt.Fprintln(out, progress.Marker+" phase setup")
	fmt.Fprintf(out, "%s steps %d\n", progress.Marker, len(setup.Steps))
	reports := setup.RunWith(ctx, env, func(name string, i, n int) {
		if i > 0 {
			fmt.Fprintln(out, progress.Marker+" step-done")
		}
		fmt.Fprintf(out, "%s step %s\n", progress.Marker, name)
	})
	fmt.Fprintln(out, progress.Marker+" step-done")
	for _, r := range reports {
		if r.Err != nil {
			fmt.Fprintf(out, "  ✗ %s: %v\n", i18n.T(r.Step), r.Err)
			continue
		}
		for _, a := range r.Actions {
			fmt.Fprintf(out, "  ✓ %s: %s\n", i18n.T(r.Step), a)
		}
	}
	return reports, nil
}

// printFailures muestra los pasos de configuración que fallaron.
func printFailures(reports []setup.Report) {
	printFailuresTo(os.Stdout, reports)
}

func printFailuresTo(w io.Writer, reports []setup.Report) {
	failed := 0
	for _, r := range reports {
		if r.Err != nil {
			failed++
			fmt.Fprintf(w, "  ✗ %s: %v\n", i18n.T(r.Step), r.Err)
		}
	}
	if failed > 0 {
		msg := i18n.N(failed, "%d paso falló", "%d pasos fallaron")
		fmt.Fprint(w, "\n"+i18n.Tf("%s. Cuando lo resuelvas, corré cactus setup para reintentar.", msg)+"\n")
	}
}

func snapshotCmd(ctx context.Context, args []string) error {
	switch {
	case len(args) == 1 && args[0] == "list":
		return snapshot.List(ctx)
	case len(args) >= 1 && args[0] == "create":
		desc := strings.Join(args[1:], " ")
		if desc == "" {
			desc = i18n.T("Snapshot a mano")
		}
		return snapshot.Create(ctx, desc)
	case len(args) == 2 && args[0] == "undo":
		return snapshot.Undo(ctx, args[1])
	}
	return i18n.New("uso: cactus snapshot list | create [descripción] | undo <número>")
}

func configDir() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return filepath.Join(os.Getenv("HOME"), ".config")
	}
	return dir
}

func currentPalette() theme.Palette {
	_, p := theme.Current(themePath())
	return p
}

func printPlan(p plan.Plan) {
	fmt.Println(i18n.Tf("Estilo: %s", p.Style))
	fmt.Println(i18n.Tf("Repos oficiales (%d): %s", len(p.Repo), strings.Join(p.Repo, " ")))
	if len(p.AUR) > 0 {
		fmt.Printf("AUR (%d): %s\n", len(p.AUR), strings.Join(p.AUR, " "))
	}
	for _, n := range p.Notes {
		fmt.Println(i18n.Tf("Aviso: %s", i18n.T(n)))
	}
}

func check(label string, ok bool) {
	mark := i18n.T("falta")
	if ok {
		mark = "ok"
	}
	fmt.Printf("[%5s] %s\n", mark, label)
}

// checkoutDir es donde install.sh dejó el código de cactus (CACTUS_DIR o
// ~/.local/share/cactus).
func checkoutDir() string {
	if d := os.Getenv("CACTUS_DIR"); d != "" {
		return d
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "cactus")
}
