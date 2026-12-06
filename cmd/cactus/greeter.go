package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/user"

	"github.com/oarpy/cactus/internal/greeter"
	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/privilege"
	"github.com/oarpy/cactus/internal/setup"
)

// greeterCmd: cactus greeter install (como root, lo corre el script de
// root de cactus install) o update (pide la contraseña y lo corre).
func greeterCmd(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return i18n.New("uso: cactus greeter update | install --user <usuario> [--keyboard <id>]")
	}
	fl := flag.NewFlagSet("greeter "+args[0], flag.ContinueOnError)
	name := fl.String("user", "", i18n.T("usuario del que se copian el tema y las tipografías"))
	kb := fl.String("keyboard", "", i18n.T("teclado (ID de cactus, por ejemplo latam)"))
	if err := fl.Parse(args[1:]); err != nil {
		return err
	}
	switch args[0] {
	case "install":
		if os.Geteuid() != 0 {
			return i18n.New("cactus greeter install corre como root: usá cactus greeter update")
		}
		fonts := make([]greeter.Font, len(setup.ShellFonts))
		for i, f := range setup.ShellFonts {
			fonts[i] = greeter.Font{URL: f[0], Name: f[1]}
		}
		if *kb == "" {
			*kb = greeter.SavedKeyboard("")
		}
		done, err := greeter.Install(ctx, greeter.Options{User: *name, Keyboard: *kb, Fonts: fonts})
		for _, d := range done {
			fmt.Println("✓", i18n.T(d))
		}
		return err
	case "update":
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		u, err := user.Current()
		if err != nil {
			return err
		}
		if *kb == "" {
			*kb = greeter.SavedKeyboard("")
		}
		cmd := []string{"greeter", "install", "--user", u.Username}
		if *kb != "" {
			cmd = append(cmd, "--keyboard", *kb)
		}
		return privilege.Run(ctx, exe, cmd...)
	}
	return i18n.Errorf("no conozco cactus greeter %s", args[0])
}
