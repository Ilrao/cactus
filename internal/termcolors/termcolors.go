// Package termcolors cambia los colores de las terminales abiertas en vivo.
//
// Manda secuencias OSC (las mismas que usa pywal) a cada pseudo-terminal
// del usuario en /dev/pts: OSC 4 para los 16 colores, 10 y 11 para el texto
// y el fondo, 12 para el cursor y 17 para la selección. Las entienden
// Ghostty, kitty, foot y Alacritty, y también llegan a tmux. Las terminales
// nuevas toman los colores de su archivo de configuración.
package termcolors

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/Oarrrr/cactus/internal/theme"
)

// Sequences arma las secuencias para una paleta.
func Sequences(p theme.Palette) string {
	var b strings.Builder
	for i, c := range p.ANSI {
		fmt.Fprintf(&b, "\x1b]4;%d;%s\x07", i, c)
	}
	fmt.Fprintf(&b, "\x1b]10;%s\x07\x1b]11;%s\x07\x1b]12;%s\x07\x1b]17;%s\x07", p.Foreground, p.Background, p.Cursor, p.Selection)
	return b.String()
}

// Broadcast escribe seq en las pseudo-terminales de dir (normalmente
// /dev/pts) que son del usuario uid, y devuelve a cuántas llegó. Las que no
// se pueden abrir (por ejemplo, otra sesión ya cerrada) se saltean.
func Broadcast(dir string, uid int, seq string) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	n := 0
	for _, e := range entries {
		name := e.Name()
		if strings.Trim(name, "0123456789") != "" { // solo /dev/pts/N, no ptmx
			continue
		}
		path := filepath.Join(dir, name)
		info, err := os.Stat(path)
		if err != nil {
			continue
		}
		if st, ok := info.Sys().(*syscall.Stat_t); !ok || int(st.Uid) != uid {
			continue
		}
		// O_NOCTTY: no adoptar la terminal; O_NONBLOCK: no quedar trabado
		// si una terminal no lee.
		f, err := os.OpenFile(path, os.O_WRONLY|syscall.O_NOCTTY|syscall.O_NONBLOCK, 0)
		if err != nil {
			continue
		}
		if _, err := f.WriteString(seq); err == nil {
			n++
		}
		f.Close()
	}
	return n
}
