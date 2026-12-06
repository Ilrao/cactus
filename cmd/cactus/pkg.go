package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/pkgsearch"
)

// pkgCmd atiende `cactus pkg search|install`.
func pkgCmd(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return i18n.New("uso: cactus pkg search [--json] <búsqueda> | install [--x11] [--json] <paquete>")
	}
	switch args[0] {
	case "search":
		fs := flag.NewFlagSet("search", flag.ContinueOnError)
		asJSON := fs.Bool("json", false, i18n.T("salida en JSON (la usa el launcher)"))
		limit := fs.Int("limit", 40, i18n.T("cantidad máxima de resultados"))
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		query := strings.Join(fs.Args(), " ")
		pkgs, err := pkgsearch.System().Search(ctx, query, *limit)
		if *asJSON {
			// query va en la respuesta para que el launcher descarte las de
			// búsquedas anteriores.
			out := map[string]any{"query": query, "packages": pkgs}
			if err != nil {
				out["error"] = err.Error()
			}
			if pkgs == nil {
				out["packages"] = []pkgsearch.Package{}
			}
			return json.NewEncoder(os.Stdout).Encode(out)
		}
		for _, p := range pkgs {
			mark := ""
			if p.Installed {
				mark = " [" + i18n.T("instalado") + "]"
			}
			if p.X11 {
				mark += " [X11]"
			}
			fmt.Printf("%s/%s %s%s\n    %s\n", p.Repo, p.Name, p.Version, mark, p.Description)
		}
		return err
	case "install":
		fs := flag.NewFlagSet("install", flag.ContinueOnError)
		x11 := fs.Bool("x11", false, i18n.T("permitir un paquete de X11"))
		asJSON := fs.Bool("json", false, i18n.T("sin preguntar nada y con el avance en JSON, una línea por evento (lo usa el launcher)"))
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if fs.NArg() != 1 {
			return i18n.New("uso: cactus pkg install [--x11] [--json] <paquete>")
		}
		name := fs.Arg(0)
		if *asJSON {
			if pkgsearch.InstallEvents(ctx, name, *x11, os.Stdout) != nil {
				os.Exit(1) // el error ya salió como evento
			}
			return nil
		}
		fmt.Println(i18n.Tf("Instalando %s…", name))
		err := pkgsearch.Install(ctx, name, *x11)
		if err == nil {
			fmt.Println("\n" + i18n.Tf("%s quedó instalado.", name))
		}
		return waitBeforeClosing(err)
	}
	return i18n.New("uso: cactus pkg search [--json] <búsqueda> | install [--x11] [--json] <paquete>")
}

// waitBeforeClosing: las ventanas flotantes de cactus se cierran al
// terminar, así que en una terminal se espera un Enter para que se pueda
// leer el resultado.
func waitBeforeClosing(err error) error {
	if fi, _ := os.Stdin.Stat(); fi != nil && fi.Mode()&os.ModeCharDevice != 0 {
		if err != nil {
			fmt.Fprintln(os.Stderr, "\ncactus:", err)
		}
		fmt.Print("\n" + i18n.T("Apretá Enter para cerrar."))
		fmt.Scanln()
		return nil
	}
	return err
}
