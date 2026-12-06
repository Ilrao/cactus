package setup

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/plan"
	snap "github.com/oarpy/cactus/internal/snapshot"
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
	lines = append(lines, hardwareServices(sel)...)
	// La pantalla de cactus arranca con tuigreet: sus archivos los pone
	// GreeterScript (en la instalación limpia, cactus-continue en el primer
	// inicio), y tuigreet queda de respaldo.
	if !has(sel["login"], "tuigreet") && !has(sel["login"], "cactus") {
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
		name := "tuigreet"
		if has(sel["login"], "cactus") {
			name = i18n.T("la de cactus")
		}
		notes = append(notes, i18n.Tf("Se reemplaza la pantalla de inicio %s por %s.", currentDM, name))
	}
	return strings.Join(lines, "\n"), notes
}

// enableService habilita un servicio y lo arranca si se puede (dentro del
// chroot de la instalación limpia no se puede: queda para el próximo arranque).
func enableService(unit string) string {
	return "systemctl enable --now " + unit + " 2>/dev/null || systemctl enable " + unit
}

// hardwareServices prende lo que usa el panel de control: Bluetooth,
// perfiles de energía y, si se eligieron, CoolerControl y OpenRGB.
func hardwareServices(sel plan.Selection) []string {
	lines := []string{
		enableService("bluetooth.service"),
		// power-profiles-daemon choca con TLP y con tuned: si alguno está
		// activo, se deja como está.
		"if ! systemctl is-enabled --quiet tlp.service 2>/dev/null && ! systemctl is-enabled --quiet tuned.service 2>/dev/null; then " + enableService("power-profiles-daemon.service") + "; fi",
	}
	if has(sel["hardware"], "fans") {
		lines = append(lines, enableService("coolercontrold.service"))
	}
	if has(sel["hardware"], "rgb") {
		// El paquete trae las reglas de udev y carga i2c-dev al arrancar; el
		// servicio deja a OpenRGB detectando los dispositivos una sola vez.
		lines = append(lines, "modprobe i2c-dev 2>/dev/null || true", enableService("openrgb.service"))
	}
	if has(sel["hardware"], "facecam") {
		// El paquete carga v4l2loopback en cada arranque con sus opciones
		// (/dev/video10, «Facecam Virtual»); acá se carga ya, salvo que esté
		// cargado con otras (por ejemplo, de OBS): ese queda hasta reiniciar.
		// Dentro del chroot de la instalación limpia no se puede: queda para
		// el arranque.
		lines = append(lines, "if [ ! -d /sys/module/v4l2loopback ]; then modprobe v4l2loopback 2>/dev/null || true; fi")
	}
	return lines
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

// ShellScript cambia la shell de login de user a la elegida, como root (así
// no hace falta chsh, que pide la contraseña a mitad de la instalación).
// Va al final del paso de root, cuando la shell ya está instalada.
func ShellScript(sel plan.Selection, user string) string {
	sh := ""
	if v := sel["shell"]; len(v) > 0 {
		sh = v[0]
	}
	if sh != "zsh" && sh != "fish" {
		return ""
	}
	q := "'" + strings.ReplaceAll(user, "'", `'\''`) + "'"
	return `if sh=$(command -v ` + sh + `); then usermod --shell "$sh" ` + q + `; fi`
}

// GreeterScript instala la pantalla de inicio de cactus con el binario de
// cactus (como root, dentro del script de root), si se eligió. bin es la
// ruta absoluta de cactus y user, el usuario del que se copian el tema y
// las tipografías. "" si no corresponde.
func GreeterScript(sel plan.Selection, bin, user string) string {
	if !has(sel["login"], "cactus") || bin == "" || user == "" {
		return ""
	}
	args := []string{shellQuote(bin), "greeter", "install", "--user", shellQuote(user)}
	if kb := first(sel["keyboard"]); kb != "" {
		args = append(args, "--keyboard", shellQuote(kb))
	}
	return strings.Join(args, " ")
}

// shellQuote pone un texto entre comillas simples para bash.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
