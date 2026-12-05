package setup

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/Ilrao/cactus/internal/plan"
	snap "github.com/Ilrao/cactus/internal/snapshot"
)

// greetdConfig abre tuigreet en la tty1 y, al entrar, inicia Niri.
// tuigreet corre en modo texto: no necesita X11 ni Wayland.
const greetdConfig = `# Generado por cactus. Se regenera con cactus setup.
[terminal]
vt = 1

[default_session]
command = "tuigreet --time --remember --remember-user-session --asterisks --greeting 'Bienvenido a cactus' --theme 'border=green;text=white;prompt=green;time=magenta;action=green;button=magenta;container=black;input=white' --cmd niri-session"
user = "greeter"
`

// RootScript devuelve los comandos de bash que configuran el sistema como
// root: hoy, la pantalla de inicio. Corre después de instalar los paquetes.
// currentDM es la pantalla de inicio activa ("" si no hay), para avisar
// que se reemplaza.
func RootScript(sel plan.Selection, currentDM string) (script string, notes []string) {
	// Snapshots: solo hace algo si la raíz es btrfs y snapper no está
	// configurado todavía.
	lines := []string{snap.SetupScript}
	// Ollama corre como servicio del sistema para que Tuna use el modelo local.
	if has(sel["tuna"], "local") || has(sel["tuna"], "both") {
		// --now falla dentro del chroot de la instalación limpia; ahí alcanza
		// con dejarlo habilitado para el próximo arranque.
		lines = append(lines, "systemctl enable --now ollama.service 2>/dev/null || systemctl enable ollama.service")
	}
	if !has(sel["login"], "tuigreet") {
		return strings.Join(lines, "\n"), nil
	}
	lines = append(lines,
		"install -d -m 755 /etc/greetd",
		"cat > /etc/greetd/config.toml <<'CACTUS_EOF'",
		strings.TrimRight(greetdConfig, "\n"),
		"CACTUS_EOF",
		// --force reemplaza el enlace display-manager.service si había otra.
		"systemctl enable --force greetd.service",
	)
	if currentDM != "" && currentDM != "greetd" {
		notes = append(notes, "Se reemplaza la pantalla de inicio "+currentDM+" por tuigreet.")
	}
	return strings.Join(lines, "\n"), notes
}

// CurrentDisplayManager devuelve el nombre de la pantalla de inicio activa,
// por ejemplo "sddm", o "" si no hay ninguna.
func CurrentDisplayManager() string {
	target, err := os.Readlink("/etc/systemd/system/display-manager.service")
	if err != nil {
		return ""
	}
	return strings.TrimSuffix(filepath.Base(target), ".service")
}

func has(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}
