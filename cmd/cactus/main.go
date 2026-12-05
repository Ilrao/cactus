// Command cactus es el CLI central del proyecto.
package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/Ilrao/cactus/internal/distro"
	"github.com/Ilrao/cactus/internal/pkg"
	"github.com/Ilrao/cactus/internal/theme"
	"github.com/Ilrao/cactus/internal/wayland"
)

var version = "dev"

const usage = `cactus: capa de escritorio para Arch y CachyOS

Uso:
  cactus doctor     Revisa la distro, la sesión Wayland y las dependencias
  cactus install    Abre el instalador
  cactus themes     Lista los estilos de tema disponibles
  cactus tuna       Habla con Tuna (todavía no implementado)
  cactus version    Muestra la versión
`

func main() {
	if len(os.Args) < 2 {
		fmt.Print(usage)
		os.Exit(2)
	}
	if os.Geteuid() == 0 {
		fail("no ejecutes cactus como root ni con sudo: cuando haga falta, cactus pide permiso con pkexec")
	}

	var err error
	switch os.Args[1] {
	case "doctor":
		err = doctor()
	case "install":
		err = install(context.Background())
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
		fail(err.Error())
	}
}

func doctor() error {
	info, err := distro.Detect()
	if err != nil {
		return err
	}
	check("Distro: "+info.Name, info.Supported)
	check("Sesión Wayland", wayland.Session())
	for _, bin := range []string{"pkexec", "niri", "gum", "git"} {
		_, err := exec.LookPath(bin)
		check(bin+" instalado", err == nil)
	}
	return nil
}

func install(ctx context.Context) error {
	info, err := distro.Detect()
	if err != nil {
		return err
	}
	if !info.Supported {
		return fmt.Errorf("%s todavía no está soportada; por ahora: Arch Linux y CachyOS", info.Name)
	}
	m, err := pkg.For(info)
	if err != nil {
		return err
	}
	fmt.Printf("Distro detectada: %s (gestor: %s)\n", info.Name, m.Name())
	// El instalador interactivo vive en installer/ (bash + gum) mientras se
	// define la TUI definitiva.
	dir := os.Getenv("CACTUS_DIR")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		dir = filepath.Join(home, ".local", "share", "cactus")
	}
	cmd := exec.CommandContext(ctx, "bash", filepath.Join(dir, "installer", "tui.sh"))
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

func check(label string, ok bool) {
	mark := "falta"
	if ok {
		mark = "ok"
	}
	fmt.Printf("[%5s] %s\n", mark, label)
}

func fail(msg string) {
	fmt.Fprintln(os.Stderr, "cactus:", msg)
	os.Exit(1)
}
