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

	"github.com/oarpy/cactus/internal/distro"
	"github.com/oarpy/cactus/internal/greeter"
	"github.com/oarpy/cactus/internal/hardware"
	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/plan"
	"github.com/oarpy/cactus/internal/progress"
	"github.com/oarpy/cactus/internal/setup"
	"github.com/oarpy/cactus/internal/system"
)

// finishCmd: cactus finish --user <usuario>. Lo corre la instalación limpia
// como root dentro del sistema nuevo (arch-chroot), antes de reiniciar: hace
// lo mismo que cactus-continue en el primer inicio, sin pedir nada. Compila
// lo de AUR como el usuario, instala con pacman y configura el sistema (ya
// es root: sin pkexec), configura al usuario y deja la pantalla de inicio
// con su tema. Lo que necesita la sesión abierta (servicios del usuario,
// gsettings) lo completa cactus setup --pending en el primer inicio de Niri.
func finishCmd(ctx context.Context, args []string) error {
	fl := flag.NewFlagSet("finish", flag.ContinueOnError)
	name := fl.String("user", "", i18n.T("el usuario de la instalación"))
	if err := fl.Parse(args); err != nil {
		return err
	}
	if os.Geteuid() != 0 {
		return i18n.New("cactus finish corre como root, dentro del sistema recién instalado")
	}
	u, err := user.Lookup(*name)
	if err != nil {
		return i18n.Errorf("no existe el usuario %q: %w", *name, err)
	}
	sel, err := plan.Load(filepath.Join(u.HomeDir, ".config", "cactus", "selection.json"))
	if err != nil {
		return i18n.Errorf("no está la selección de la instalación: %w", err)
	}
	// Los mensajes del final de la instalación, en el idioma elegido.
	if locale := first(sel["language"]); locale != "" {
		i18n.Set(system.UILanguage(locale))
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	info, err := distro.Detect()
	if err != nil {
		return err
	}
	p := plan.Build(sel, info, hardware.GPUs())

	rootScript, _ := setup.RootScript(sel, "")
	if sh := setup.ShellScript(sel, u.Username); sh != "" {
		rootScript += "\n" + sh
	}
	if gs := setup.GreeterScript(sel, exe, u.Username); gs != "" {
		rootScript += "\n" + gs
	}
	if err := plan.Execute(ctx, p, rootScript, os.Stdout, plan.Options{Direct: true, BuildAs: u}); err != nil {
		return err
	}

	// La configuración del usuario, como el usuario. Que falle algún paso
	// (los que necesitan la sesión) no corta: se repite en el primer inicio.
	if err := runAs(ctx, u, os.Stdout, exe, "setup"); err != nil {
		fmt.Fprintln(os.Stdout, i18n.Tf("La configuración del usuario no terminó: %v", err))
	}
	if err := markSetupPending(u); err != nil {
		return err
	}

	// La pantalla de inicio, otra vez: ahora con el tema y las tipografías
	// que acaba de dejar cactus setup.
	if gs := setup.GreeterScript(sel, exe, u.Username); gs != "" {
		fonts := make([]greeter.Font, len(setup.ShellFonts))
		for i, f := range setup.ShellFonts {
			fonts[i] = greeter.Font{URL: f[0], Name: f[1]}
		}
		if _, err := greeter.Install(ctx, greeter.Options{User: u.Username, Home: u.HomeDir, Keyboard: first(sel["keyboard"]), Fonts: fonts}); err != nil {
			fmt.Fprintln(os.Stdout, i18n.Tf("La pantalla de inicio queda con el tema de cactus: %v", err))
		}
	}
	fmt.Fprintln(os.Stdout, progress.Marker+" done")
	return nil
}

// runAs corre un programa como el usuario u (cactus está como root).
func runAs(ctx context.Context, u *user.User, out io.Writer, prog string, args ...string) error {
	c := exec.CommandContext(ctx, prog, args...)
	c.SysProcAttr, c.Env = plan.Credential(u)
	// Que cactus setup hable en el idioma de la instalación.
	c.Env = append(c.Env, "CACTUS_LANG="+i18n.Lang())
	c.Dir = u.HomeDir
	c.Stdout, c.Stderr = out, out
	return c.Run()
}

// setupPendingPath es la marca de que falta repetir cactus setup con la
// sesión abierta (la deja cactus finish; la usa cactus setup --pending).
func setupPendingPath(home string) string {
	return filepath.Join(home, ".local", "state", "cactus", "setup-pending")
}

func markSetupPending(u *user.User) error {
	path := setupPendingPath(u.HomeDir)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte("cactus finish\n"), 0o644); err != nil {
		return err
	}
	attr, _ := plan.Credential(u)
	for _, p := range []string{filepath.Join(u.HomeDir, ".local"), filepath.Join(u.HomeDir, ".local", "state"), filepath.Dir(path), path} {
		if err := os.Lchown(p, int(attr.Credential.Uid), int(attr.Credential.Gid)); err != nil {
			return err
		}
	}
	return nil
}
