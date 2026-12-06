// Package snapshot saca snapshots de btrfs con snapper antes de los cambios
// grandes, para poder volver atrás.
//
// Todo corre como root con pkexec. Si la raíz no es btrfs o snapper no está
// configurado, los scripts no hacen nada y el cambio sigue igual.
package snapshot

import (
	"context"
	"strconv"
	"strings"

	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/privilege"
)

// Config es la configuración de snapper para la raíz.
const Config = "root"

// SetupScript configura snapper para la raíz si es btrfs y todavía no está
// configurado. Es idempotente.
//
// Si /.snapshots ya existe (la instalación limpia lo deja como el
// subvolumen @.snapshots, montado), snapper create-config no sirve: quiere
// crear ese subvolumen. Entonces se escribe la configuración desde la
// plantilla de snapper y se la registra, sin desmontar ni volver a montar
// nada (dentro del chroot de archinstall, /etc/fstab todavía no tiene esa
// entrada y mount /.snapshots fallaba).
const SetupScript = `if [ "$(findmnt -n -o FSTYPE /)" = btrfs ] && [ ! -f /etc/snapper/configs/root ]; then
  if [ -e /.snapshots ]; then
    install -d -m 755 /etc/snapper/configs
    install -m 640 /usr/share/snapper/config-templates/default /etc/snapper/configs/root
    sed -i -E 's|^SUBVOLUME=.*|SUBVOLUME="/"|; s|^FSTYPE=.*|FSTYPE="btrfs"|' /etc/snapper/configs/root
    if [ -f /etc/conf.d/snapper ] && grep -q '^SNAPPER_CONFIGS=' /etc/conf.d/snapper; then
      sed -i -E 's/^SNAPPER_CONFIGS="([^"]*)"/SNAPPER_CONFIGS="\1 root"/; s/^SNAPPER_CONFIGS=" root"/SNAPPER_CONFIGS="root"/' /etc/conf.d/snapper
    else
      install -d -m 755 /etc/conf.d
      echo 'SNAPPER_CONFIGS="root"' >> /etc/conf.d/snapper
    fi
  else
    snapper --no-dbus --config root create-config /
  fi
  chmod 750 /.snapshots
  snapper --no-dbus --config root set-config TIMELINE_CREATE=no NUMBER_LIMIT=10 NUMBER_LIMIT_IMPORTANT=5
fi
if [ -f /etc/snapper/configs/root ]; then
  systemctl enable snapper-cleanup.timer
fi`

// wrapScript corre un comando ($1) entre un snapshot "pre" y uno "post"
// con la descripción $2. Si snapper no está configurado, corre el comando
// solo. Al final escribe una línea con Marker y el número del "pre" (así
// Tuna sabe qué deshacer). Devuelve el código de salida del comando.
const wrapScript = `cmd=$1; desc=$2; pre=
if [ -f /etc/snapper/configs/root ]; then
  pre=$(snapper --config root create --type pre --print-number --cleanup-algorithm number --description "$desc" 2>/dev/null) || pre=
fi
bash -c "$cmd"; rc=$?
if [ -n "$pre" ]; then
  snapper --config root create --type post --pre-number "$pre" --cleanup-algorithm number --description "$desc" >/dev/null 2>&1
  echo "::cactus-snapshot:: $pre"
fi
exit $rc`

// Marker empieza la línea con el número del snapshot "pre" que escribe Wrap.
const Marker = "::cactus-snapshot:: "

// TakeMarkers saca de out las líneas de Marker y devuelve el resto y los
// números de los snapshots, en el orden en que se sacaron.
func TakeMarkers(out string) (string, []int) {
	if !strings.Contains(out, Marker) {
		return out, nil
	}
	var keep []string
	var pres []int
	for _, line := range strings.Split(out, "\n") {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(line), strings.TrimSpace(Marker)); ok {
			if n, err := strconv.Atoi(strings.TrimSpace(rest)); err == nil {
				pres = append(pres, n)
				continue
			}
		}
		keep = append(keep, line)
	}
	return strings.Join(keep, "\n"), pres
}

// Wrap devuelve los argumentos de bash para correr command (como root)
// entre dos snapshots: bash -c <script> cactus <command> <descripción>.
func Wrap(command, description string) []string {
	return []string{"bash", "-c", wrapScript, "cactus-snapshot", command, Describe(description)}
}

// Describe acorta una descripción para que entre bien en la lista.
func Describe(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 80 {
		s = string(r[:79]) + "…"
	}
	return s
}

// NeedsOwnSnapshot dice si conviene sacar un snapshot antes de un comando.
// Los de pacman, paru y yay no lo necesitan: snap-pac ya saca uno antes y
// otro después de cada instalación.
func NeedsOwnSnapshot(command string) bool {
	first := strings.Fields(strings.TrimSpace(command))
	if len(first) == 0 {
		return false
	}
	switch first[0] {
	case "pacman", "paru", "yay":
		return false
	}
	return true
}

// undoScript revierte los cambios hechos desde el snapshot $1. Si $1 es un
// "pre", revierte solo hasta su "post" (es decir, deshace ese cambio).
const undoScript = `n=$1
post=$(snapper --csvout --no-headers --config root list --columns number,pre-number | awk -F, -v n="$n" '$2 == n { print $1; exit }')
if [ -n "$post" ]; then
  snapper --config root undochange "$n..$post"
else
  snapper --config root undochange "$n..0"
fi`

// undoManyScript deshace varios cambios, cada uno entre su "pre" y su
// "post", en el orden de los argumentos (del más nuevo al más viejo). El
// primer argumento es el aviso (formato de printf con %s para el número)
// si falta el "post", ya traducido.
const undoManyScript = `msg=$1; shift
for n in "$@"; do
  post=$(snapper --csvout --no-headers --config root list --columns number,pre-number | awk -F, -v n="$n" '$2 == n { print $1; exit }')
  [ -n "$post" ] || { printf "$msg\n" "$n" >&2; exit 1; }
  snapper --config root undochange "$n..$post" || exit 1
done`

// UndoMany deshace los cambios de varios pares de snapshots con un solo
// pedido de contraseña, del más nuevo al más viejo.
func UndoMany(ctx context.Context, pres []int) error {
	if len(pres) == 0 {
		return nil
	}
	args := []string{"bash", "-c", undoManyScript, "cactus-undo", i18n.T("no está el snapshot que cierra el %s")}
	for i := len(pres) - 1; i >= 0; i-- {
		args = append(args, strconv.Itoa(pres[i]))
	}
	return privilege.Run(ctx, args[0], args[1:]...)
}

// Create saca un snapshot a mano y muestra su número.
func Create(ctx context.Context, description string) error {
	return privilege.Run(ctx, "snapper", "--config", Config, "create", "--print-number",
		"--cleanup-algorithm", "number", "--userdata", "important=yes", "--description", Describe(description))
}

// List muestra los snapshots.
func List(ctx context.Context) error {
	return privilege.Run(ctx, "snapper", "--config", Config, "list", "--columns", "number,type,pre-number,date,description")
}

// Undo revierte los cambios de un snapshot.
func Undo(ctx context.Context, number string) error {
	if _, err := strconv.Atoi(number); err != nil {
		return i18n.Errorf("el número de snapshot tiene que ser un número: %q", number)
	}
	return privilege.Run(ctx, "bash", "-c", undoScript, "cactus-undo", number)
}
