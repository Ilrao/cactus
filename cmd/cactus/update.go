package main

import (
	"bufio"
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/progress"
)

// updateCmd: cactus update [--ref <rama>] [--force] [--greeter]. Actualiza
// cactus en un sistema que ya lo tiene, sin abrir el instalador: baja el
// código a la carpeta donde lo dejó install.sh, compila el binario nuevo, lo
// pone en lugar del viejo y corre `cactus setup` con el nuevo (que es el que
// trae la shell nueva adentro). No pide contraseña; --greeter además pasa la
// shell y el tema a la pantalla de inicio (`cactus greeter update`, que sí).
func updateCmd(ctx context.Context, args []string) error {
	if os.Geteuid() == 0 {
		return i18n.New("no ejecutes cactus update como root: actualiza el cactus de tu usuario")
	}
	fl := flag.NewFlagSet("update", flag.ContinueOnError)
	ref := fl.String("ref", "", i18n.T("rama o etiqueta (por defecto, la que ya está)"))
	force := fl.Bool("force", false, i18n.T("compilar y aplicar aunque no haya cambios"))
	withGreeter := fl.Bool("greeter", false, i18n.T("actualizar también la pantalla de inicio (pide la contraseña)"))
	if err := fl.Parse(args); err != nil {
		return err
	}
	if fl.NArg() > 0 {
		return i18n.New("uso: cactus update [--ref <rama>] [--force] [--greeter]")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	u := updater{
		Dir:    checkoutDir(),
		Bin:    filepath.Join(home, ".local", "bin", "cactus"),
		Ref:    *ref,
		Force:  *force,
		Out:    os.Stdout,
		Run:    runIn,
		Output: outputIn,
	}
	changed, err := u.Update(ctx)
	if err != nil {
		return err
	}
	if !changed {
		return nil
	}
	// El binario que está corriendo es el viejo: setup (y greeter) van con el nuevo.
	fmt.Fprintln(u.Out, "\n"+i18n.T("Aplicando la configuración…"))
	if err := runNewSetup(ctx, u.Bin, u.Out); err != nil {
		return err
	}
	if *withGreeter {
		fmt.Fprintln(u.Out, "\n"+i18n.T("Actualizando la pantalla de inicio…"))
		return runIn(ctx, "", u.Bin, "greeter", "update")
	}
	if _, err := os.Stat("/usr/share/cactus/greeter"); err == nil {
		fmt.Fprintln(u.Out, "\n"+i18n.T("Para pasar los cambios a la pantalla de inicio: cactus greeter update"))
	}
	return nil
}

// updater baja, compila y reemplaza el binario. Run corre un comando
// mostrando su salida y Output devuelve la salida de uno (los dos en la
// carpeta dir; se cambian en las pruebas).
type updater struct {
	Dir, Bin, Ref string
	Force         bool
	Out           io.Writer
	Run           func(ctx context.Context, dir, name string, args ...string) error
	Output        func(ctx context.Context, dir, name string, args ...string) (string, error)
}

// Update deja el binario nuevo en Bin. Devuelve false si ya estaba al día.
func (u updater) Update(ctx context.Context) (bool, error) {
	if _, err := os.Stat(filepath.Join(u.Dir, ".git")); err != nil {
		return false, i18n.Errorf("no está el código de cactus en %s; instalalo con: curl -fsSL https://oarpy.github.io/cactus/install.sh | bash", u.Dir)
	}
	ref := u.Ref
	if ref == "" {
		cur, err := u.Output(ctx, u.Dir, "git", "rev-parse", "--abbrev-ref", "HEAD")
		if err != nil {
			return false, err
		}
		ref = cur
		if ref == "" || ref == "HEAD" {
			ref = "main"
		}
	}
	before, err := u.Output(ctx, u.Dir, "git", "rev-parse", "HEAD")
	if err != nil {
		return false, err
	}

	fmt.Fprintln(u.Out, i18n.Tf("Buscando la última versión de %s…", ref))
	if err := u.Run(ctx, u.Dir, "git", "fetch", "-q", "--depth", "1", "origin", ref); err != nil {
		return false, i18n.Errorf("no se pudo bajar %s: %w", ref, err)
	}
	after, err := u.Output(ctx, u.Dir, "git", "rev-parse", "FETCH_HEAD")
	if err != nil {
		return false, err
	}
	if after == before && !u.Force {
		fmt.Fprintln(u.Out, i18n.Tf("cactus ya está al día (%s).", short(after)))
		return false, nil
	}
	if err := u.Run(ctx, u.Dir, "git", "checkout", "-q", "-B", ref, "FETCH_HEAD"); err != nil {
		return false, err
	}
	if after != before {
		fmt.Fprintln(u.Out, i18n.Tf("Código nuevo: %s → %s", short(before), short(after)))
	}

	fmt.Fprintln(u.Out, i18n.T("Compilando cactus…"))
	if err := os.MkdirAll(filepath.Dir(u.Bin), 0o755); err != nil {
		return false, err
	}
	// Se compila al lado y se cambia de una: el binario viejo puede estar
	// corriendo (la shell, Niri) y nunca queda uno a medio escribir.
	tmp := u.Bin + ".new"
	if err := u.Run(ctx, u.Dir, "go", "build", "-o", tmp, "./cmd/cactus"); err != nil {
		os.Remove(tmp)
		return false, i18n.Errorf("no se pudo compilar: %w", err)
	}
	if err := os.Rename(tmp, u.Bin); err != nil {
		os.Remove(tmp)
		return false, err
	}
	fmt.Fprintln(u.Out, i18n.Tf("✓ cactus actualizado en %s", u.Bin))
	return true, nil
}

func short(rev string) string {
	if len(rev) > 7 {
		return rev[:7]
	}
	return rev
}

func runIn(ctx context.Context, dir, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func outputIn(ctx context.Context, dir, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return "", fmt.Errorf("%s: %s", name, msg)
		}
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// runNewSetup corre `cactus setup` con el binario nuevo y muestra su salida sin
// los avisos para la pantalla de progreso: cada paso como "· Nombre".
func runNewSetup(ctx context.Context, bin string, out io.Writer) error {
	cmd := exec.CommandContext(ctx, bin, "setup")
	cmd.Stdin = os.Stdin
	cmd.Stderr = os.Stderr
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	tidySetup(pipe, out)
	return cmd.Wait()
}

// tidySetup copia la salida de setup sacando las líneas de progress.Marker
// (los pasos quedan como "· Nombre") y el "Configurando…" del principio.
func tidySetup(r io.Reader, w io.Writer) {
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := sc.Text()
		if rest, ok := strings.CutPrefix(line, progress.Marker+" step "); ok {
			fmt.Fprintln(w, "  ·", i18n.T(rest))
			continue
		}
		// setup corre en el mismo idioma que este cactus (lo elige igual).
		if t := strings.TrimSpace(line); strings.HasPrefix(line, progress.Marker) || t == "Configurando…" || t == i18n.T("Configurando…") {
			continue
		}
		fmt.Fprintln(w, line)
	}
}
