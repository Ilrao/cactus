// Package wayland verifica que la sesión sea Wayland.
//
// Regla del proyecto: todo corre en Wayland, nada de X11.
package wayland

import "os"

// Session informa si la sesión actual es Wayland.
func Session() bool {
	return os.Getenv("WAYLAND_DISPLAY") != "" || os.Getenv("XDG_SESSION_TYPE") == "wayland"
}

// AppFlags son los flags que fuerzan Wayland nativo en apps que por defecto
// caen en XWayland.
var AppFlags = map[string][]string{
	// Electron y Chromium
	"electron": {"--ozone-platform=wayland", "--enable-features=WaylandWindowDecorations"},
	// IDEs de JetBrains, incluido Android Studio (se agrega a *.vmoptions)
	"jetbrains": {"-Dawt.toolkit.name=WLToolkit"},
}
