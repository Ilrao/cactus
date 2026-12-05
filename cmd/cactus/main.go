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

	"github.com/Ilrao/cactus/internal/distro"
	"github.com/Ilrao/cactus/internal/hardware"
	"github.com/Ilrao/cactus/internal/plan"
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
  cactus themes               Lista los estilos de tema disponibles
  cactus tuna                 Habla con Tuna (todavía no implementado)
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
	case "themes":
		for _, s := range theme.Styles {
			fmt.Println(s)
		}
	case "tuna":
		err = fmt.Errorf("Tuna todavía no está implementado")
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
	if err := fs.Parse(args); err != nil {
		return err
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
	build := func(s plan.Selection) plan.Plan { return plan.Build(s, info, gpus) }

	final, err := tea.NewProgram(tui.New(info, plan.Defaults(), build), tea.WithAltScreen()).Run()
	if err != nil {
		return err
	}
	res := final.(tui.Model).Result()
	if !res.Confirmed {
		fmt.Println("Instalación cancelada. No se cambió nada.")
		return nil
	}

	p := build(res.Selection)
	printPlan(p)
	if *dryRun {
		fmt.Println("\nModo de prueba: no se instaló nada.")
		return nil
	}

	if err := plan.Execute(ctx, p, os.Stdout); err != nil {
		return err
	}
	if dir, err := os.UserConfigDir(); err == nil {
		path := filepath.Join(dir, "cactus", "seleccion.json")
		if err := plan.Save(res.Selection, path); err == nil {
			fmt.Println("Tu selección quedó guardada en", path)
		}
	}
	fmt.Println("Listo. Cerrá sesión y entrá a Niri para usar cactus.")
	return nil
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
