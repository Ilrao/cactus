package archinstall

import (
	"fmt"
	"regexp"
)

var (
	userRe = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,31}$`)
	hostRe = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$`)
)

// Nombres que ya existen en el sistema base.
var reservedUsers = map[string]bool{"root": true, "bin": true, "daemon": true, "nobody": true, "mail": true, "ftp": true, "http": true, "git": true}

// ValidUsername explica qué está mal con un nombre de usuario, o devuelve nil.
func ValidUsername(u string) error {
	if !userRe.MatchString(u) {
		return fmt.Errorf("usá minúsculas, números, guion o guion bajo, y empezá con una letra")
	}
	if reservedUsers[u] {
		return fmt.Errorf("%q ya lo usa el sistema, elegí otro", u)
	}
	return nil
}

// ValidHostname explica qué está mal con un nombre de equipo, o devuelve nil.
func ValidHostname(h string) error {
	if !hostRe.MatchString(h) {
		return fmt.Errorf("usá letras, números y guiones (sin espacios ni guion al principio o al final)")
	}
	return nil
}

// MinPassword es el largo mínimo de la contraseña.
const MinPassword = 3

// ValidPassword explica qué está mal con una contraseña, o devuelve nil.
func ValidPassword(p string) error {
	if len([]rune(p)) < MinPassword {
		return fmt.Errorf("tiene que tener al menos %d caracteres", MinPassword)
	}
	return nil
}
