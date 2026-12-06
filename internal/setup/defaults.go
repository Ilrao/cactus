package setup

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/oarpy/cactus/internal/i18n"
)

// filesDesktop es el .desktop de cada gestor de archivos (Yazi corre en la
// terminal: no se pone como predeterminado para abrir carpetas).
var filesDesktop = map[string]string{
	"nautilus": "org.gnome.Nautilus.desktop",
	"thunar":   "thunar.desktop",
	"ski":      "ski.desktop",
}

const portalsHeader = "# Generado por cactus: Ski elige los archivos en los diálogos de Abrir y Guardar.\n"

// portalsConf es el niri-portals.conf de Niri con Ski para elegir
// archivos (y GNOME si Ski no está).
const portalsConf = portalsHeader + `[preferred]
default=gnome;gtk;
org.freedesktop.impl.portal.Access=gtk;
org.freedesktop.impl.portal.Notification=gtk;
org.freedesktop.impl.portal.Secret=oo7-portal;gnome-keyring;
org.freedesktop.impl.portal.FileChooser=ski;gnome;gtk;
`

// defaultAppsStep pone el gestor de archivos elegido como predeterminado
// para abrir carpetas y, si es Ski, también para los diálogos de archivos.
func defaultAppsStep(_ context.Context, e Env) ([]string, error) {
	files := first(e.chosen("files"))
	var out []string

	if id, ok := filesDesktop[files]; ok {
		path := filepath.Join(e.ConfigDir, "mimeapps.list")
		changed, err := setMimeDefault(path, "inode/directory", id)
		if err != nil {
			return nil, err
		}
		out = append(out, done(changed, i18n.Tf("Carpetas: se abren con %s", files), i18n.Tf("Las carpetas ya se abrían con %s", files))...)
	}

	ski := files == "ski"
	portals := filepath.Join(e.ConfigDir, "xdg-desktop-portal", "niri-portals.conf")
	// Si era de cactus para Ski y ya no se eligió, vuelven los de Niri.
	ours := func(b string) bool { return strings.HasPrefix(b, portalsHeader) }
	switch changed, err := ownedFile(portals, portalsConf, ski, ours); {
	case err != nil:
		return out, err
	case changed && ski:
		out = append(out, i18n.T("Diálogos de Abrir y Guardar con Ski (se aplica en la próxima sesión)"))
	case changed:
		out = append(out, i18n.T("Diálogos de archivos: vuelven los de siempre"))
	}

	// "Mostrar en carpeta" (org.freedesktop.FileManager1): el paquete de Ski
	// no lo instala en el sistema porque choca con el de otros gestores.
	service := filepath.Join(e.DataDir, "dbus-1", "services", "org.freedesktop.FileManager1.service")
	isSki := func(b string) bool { return b == skiFileManager }
	switch changed, err := ownedFile(service, skiFileManager, ski, isSki); {
	case err != nil:
		return out, err
	case changed && ski:
		out = append(out, i18n.T("\"Mostrar en carpeta\" abre Ski"))
	}
	return out, nil
}

// skiFileManager es el servicio de D-Bus que hace que "Mostrar en carpeta"
// (de los navegadores y otras apps) abra Ski. Es el que trae Ski; va en el
// usuario, que tiene prioridad sobre los de /usr/share/dbus-1/services. Sin
// comentarios: cactus reconoce el suyo porque es exactamente este.
const skiFileManager = `[D-BUS Service]
Name=org.freedesktop.FileManager1
Exec=/usr/bin/ski --portal
`

// ownedFile deja path con content si want; si no, lo borra solo cuando ours
// dice que lo escribió cactus (uno hecho por el usuario no se toca).
func ownedFile(path, content string, want bool, ours func(string) bool) (bool, error) {
	if want {
		return writeFile(path, content)
	}
	b, err := os.ReadFile(path)
	if err != nil || !ours(string(b)) {
		return false, nil
	}
	return true, os.Remove(path)
}

// setMimeDefault deja mime=desktop en [Default Applications] de
// mimeapps.list, sin tocar el resto del archivo.
func setMimeDefault(path, mime, desktop string) (bool, error) {
	b, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return false, err
	}
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if len(lines) == 1 && lines[0] == "" {
		lines = nil
	}
	entry := mime + "=" + desktop
	section, inDefaults, set := -1, false, false
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "[") {
			inDefaults = t == "[Default Applications]"
			if inDefaults {
				section = i
			}
			continue
		}
		if inDefaults && strings.HasPrefix(t, mime+"=") {
			if t == entry {
				return false, nil
			}
			lines[i], set = entry, true
		}
	}
	switch {
	case set:
	case section >= 0:
		lines = append(lines[:section+1], append([]string{entry}, lines[section+1:]...)...)
	default:
		if len(lines) > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, "[Default Applications]", entry)
	}
	return writeFile(path, strings.Join(lines, "\n")+"\n")
}
