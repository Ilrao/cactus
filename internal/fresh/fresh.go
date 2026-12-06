// Package fresh hace la instalación limpia desde el ISO: arma la
// configuración de archinstall, lo ejecuta y deja preparado el sistema nuevo
// para terminar de instalar cactus en el primer inicio.
package fresh

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/oarpy/cactus/internal/archinstall"
	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/plan"
	"github.com/oarpy/cactus/internal/system"
)

// Ref es la rama de cactus que se está instalando (CACTUS_REF, que pone
// install.sh; por defecto main).
func Ref() string {
	if r := os.Getenv("CACTUS_REF"); r != "" {
		return r
	}
	return "main"
}

// BootstrapURL es el script que termina la instalación en el sistema nuevo,
// de la misma rama.
func BootstrapURL(ref string) string {
	return "https://raw.githubusercontent.com/oarpy/cactus/" + ref + "/install.sh"
}

// Input arma la entrada de archinstall a partir de la selección.
// rootScript son comandos extra que corren como root dentro del sistema
// nuevo, como la configuración de la pantalla de inicio.
func Input(sel plan.Selection, password string, p plan.Plan, disks []system.Disk, rootScript string) (archinstall.Input, error) {
	get := func(k string) string {
		if v := sel[k]; len(v) > 0 {
			return v[0]
		}
		return ""
	}
	var disk system.Disk
	for _, d := range disks {
		if d.Path == get("disk") {
			disk = d
		}
	}
	if disk.Path == "" {
		return archinstall.Input{}, i18n.Errorf("no se encontró el disco %q", get("disk"))
	}
	kb, ok := system.KeyboardByID(get("keyboard"))
	if !ok {
		return archinstall.Input{}, i18n.Errorf("teclado desconocido: %q", get("keyboard"))
	}
	user := get("username")
	post, err := postInstall(user, sel)
	if err != nil {
		return archinstall.Input{}, err
	}
	if rootScript != "" {
		post = append(post, "set -e\n"+rootScript)
	}
	return archinstall.Input{
		Disk:        disk,
		Hostname:    get("hostname"),
		Username:    user,
		Password:    password,
		Locale:      get("language"),
		Keyboard:    kb,
		Timezone:    get("timezone"),
		Packages:    p.Repo,
		PostInstall: post,
	}, nil
}

// firstTerminal es la terminal elegida, lista para recibir un comando.
func firstTerminal(sel plan.Selection) string {
	term := ""
	if t := sel["terminal"]; len(t) > 0 {
		term = t[0]
	}
	switch term {
	case "ghostty", "alacritty":
		return term + " -e"
	case "kitty":
		return "kitty"
	}
	return "foot"
}

// shellQuote pone un texto entre comillas simples para bash.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// postInstall deja la selección guardada en el home del usuario y un
// comando, cactus-continue, para instalar lo que falta (AUR y la
// configuración) después de reiniciar.
func postInstall(user string, sel plan.Selection) ([]string, error) {
	if err := archinstall.ValidUsername(user); err != nil {
		return nil, err
	}
	b, err := json.MarshalIndent(sel, "", "  ")
	if err != nil {
		return nil, err
	}
	home := "/home/" + user
	script := strings.Join([]string{
		"set -e",
		// Primer inicio de Niri: todavía no hay configuración de cactus (ni
		// atajos), así que abre la terminal con cactus-continue. cactus setup
		// saca esta línea al terminar.
		"install -d -m 755 " + home + "/.config/niri",
		"cat > " + home + "/.config/niri/config.kdl <<'CACTUS_EOF'",
		"// Tu configuración de Niri. cactus-continue la completa.",
		`spawn-at-startup "sh" "-c" "test -x $HOME/.local/bin/cactus || exec ` + firstTerminal(sel) + ` cactus-continue"`,
		"CACTUS_EOF",
		"install -d -m 755 " + home + "/.config/cactus",
		"cat > " + home + "/.config/cactus/selection.json <<'CACTUS_EOF'",
		string(b),
		"CACTUS_EOF",
		"chown -R " + user + ":" + user + " " + home + "/.config",
		"cat > /usr/local/bin/cactus-continue <<'CACTUS_EOF'",
		"#!/usr/bin/env bash",
		"# Termina la instalación de cactus: paquetes de AUR y configuración.",
		"curl -fsSL " + BootstrapURL(Ref()) + " | CACTUS_REF=" + shellQuote(Ref()) + " bash",
		"CACTUS_EOF",
		"chmod 755 /usr/local/bin/cactus-continue",
		"cat > /etc/profile.d/cactus.sh <<'CACTUS_EOF'",
		`if [ ! -x "$HOME/.local/bin/cactus" ] && [ -t 1 ]; then`,
		`  echo "` + i18n.T("Para terminar de instalar cactus, ejecutá: cactus-continue") + `"`,
		"fi",
		"CACTUS_EOF",
	}, "\n")
	return []string{script}, nil
}

// Files escribe la configuración y las credenciales en una carpeta nueva.
// Las credenciales quedan con permisos 600. Hay que llamar a cleanup al
// terminar para borrarlas.
func Files(in archinstall.Input) (cfgPath, credsPath string, cleanup func(), err error) {
	cfg, creds, err := archinstall.Build(in, archinstall.NewID)
	if err != nil {
		return "", "", nil, err
	}
	dir, err := os.MkdirTemp("", "cactus-archinstall-")
	if err != nil {
		return "", "", nil, err
	}
	cleanup = func() { os.RemoveAll(dir) }
	cfgPath = filepath.Join(dir, "config.json")
	credsPath = filepath.Join(dir, "creds.json")
	if err := os.WriteFile(cfgPath, cfg, 0o600); err != nil {
		cleanup()
		return "", "", nil, err
	}
	if err := os.WriteFile(credsPath, creds, 0o600); err != nil {
		cleanup()
		return "", "", nil, err
	}
	return cfgPath, credsPath, cleanup, nil
}

// Args son los argumentos de archinstall. --skip-wkd: archinstall espera a
// que arranque archlinux-keyring-wkd-sync.timer, que el ISO de CachyOS no
// activa, y se quedaba esperando para siempre. install.sh ya actualiza el
// llavero antes, así que no hace falta.
func Args(cfgPath, credsPath string) []string {
	return []string{"--config", cfgPath, "--creds", credsPath, "--silent", "--skip-wkd"}
}

// EnsureArchinstall instala archinstall con pacman si no está (algunos ISO,
// como cachyos-min-install, no lo traen; está en los repos de Arch, que el
// ISO de CachyOS también usa). Corre como root, en el ISO.
func EnsureArchinstall(ctx context.Context, out io.Writer) error {
	if _, err := exec.LookPath("archinstall"); err == nil {
		return nil
	}
	fmt.Fprintln(out, i18n.T("No está archinstall: lo instalo…"))
	cmd := exec.CommandContext(ctx, "pacman", "-Sy", "--needed", "--noconfirm", "archinstall")
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Run(); err != nil {
		return i18n.Errorf("no se pudo instalar archinstall (¿hay conexión a internet?): %w", err)
	}
	if _, err := exec.LookPath("archinstall"); err != nil {
		return i18n.Errorf("se instaló archinstall pero no aparece en el PATH: %w", err)
	}
	return nil
}

// Run ejecuta archinstall en modo silencioso, con lo que imprime en out.
func Run(ctx context.Context, cfgPath, credsPath string, out io.Writer) error {
	if err := EnsureArchinstall(ctx, out); err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, "archinstall", Args(cfgPath, credsPath)...)
	cmd.Stdout, cmd.Stderr = out, out
	return cmd.Run()
}
