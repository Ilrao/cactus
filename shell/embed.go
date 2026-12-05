// Package shell trae los archivos de cactushell (QML para Quickshell)
// dentro del binario de cactus. cactus setup los copia a
// ~/.config/quickshell/cactus.
package shell

import "embed"

// Files tiene la carpeta cactus/ con shell.qml y sus módulos.
//
//go:embed all:cactus
var Files embed.FS
