// Package i18n traduce los textos de cactus en Go (el instalador, los
// comandos y sus mensajes). Los textos se escriben en español y pasan por
// T, Tf, Errorf o N, que devuelven el del idioma elegido; las traducciones
// están en locales/<idioma>.json con el texto en español como clave.
// TestI18n revisa que estén todas.
//
// El idioma es, en orden: CACTUS_LANG, el de Ajustes (language de
// ~/.config/cactus/shell.json), el de LC_ALL, LC_MESSAGES o LANG, y si
// no, español. Durante las pruebas es español salvo que se elija otro con
// Set.
package i18n

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

// Languages son los idiomas de la interfaz (los mismos que system.UILanguages).
var Languages = []string{"es", "en", "pt", "ja"}

//go:embed locales/*.json
var locales embed.FS

var (
	mu     sync.RWMutex
	lang   string // "" = todavía no se resolvió
	tables = map[string]map[string]string{}
)

// Normalize lleva un locale (es_AR, en_US.UTF-8, ja) a uno de Languages;
// "" si no es ninguno.
func Normalize(locale string) string {
	l := strings.ToLower(locale)
	if i := strings.IndexAny(l, "_.@-"); i >= 0 {
		l = l[:i]
	}
	if slices.Contains(Languages, l) {
		return l
	}
	return ""
}

// Detect resuelve el idioma del usuario (ver el comentario del paquete).
func Detect() string {
	if l := Normalize(os.Getenv("CACTUS_LANG")); l != "" {
		return l
	}
	if l := fromShellJSON(); l != "" {
		return l
	}
	for _, v := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if s := os.Getenv(v); s != "" {
			if l := Normalize(s); l != "" {
				return l
			}
			// Un locale que cactus no tiene (de_DE, C) cuenta igual: español.
			return "es"
		}
	}
	return "es"
}

func fromShellJSON() string {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		dir = filepath.Join(home, ".config")
	}
	b, err := os.ReadFile(filepath.Join(dir, "cactus", "shell.json"))
	if err != nil {
		return ""
	}
	var cfg struct {
		Language string `json:"language"`
	}
	if json.Unmarshal(b, &cfg) != nil {
		return ""
	}
	return Normalize(cfg.Language)
}

// Lang es el idioma que se está usando.
func Lang() string {
	mu.RLock()
	l := lang
	mu.RUnlock()
	if l != "" {
		return l
	}
	if testing.Testing() {
		l = "es"
	} else {
		l = Detect()
	}
	mu.Lock()
	if lang == "" {
		lang = l
	}
	l = lang
	mu.Unlock()
	return l
}

// Set elige el idioma (por ejemplo, el que se eligió en el instalador). Un
// idioma que no existe deja español.
func Set(l string) {
	if n := Normalize(l); n != "" {
		l = n
	} else {
		l = "es"
	}
	mu.Lock()
	lang = l
	mu.Unlock()
}

func table(l string) map[string]string {
	mu.RLock()
	t, ok := tables[l]
	mu.RUnlock()
	if ok {
		return t
	}
	t = map[string]string{}
	if b, err := locales.ReadFile("locales/" + l + ".json"); err == nil {
		_ = json.Unmarshal(b, &t)
	}
	mu.Lock()
	tables[l] = t
	mu.Unlock()
	return t
}

// T devuelve el texto en el idioma elegido (o el mismo, si no hay traducción).
func T(s string) string {
	l := Lang()
	if l == "es" {
		return s
	}
	if t := table(l)[s]; t != "" {
		return t
	}
	return s
}

// Tf es fmt.Sprintf con el formato traducido. Para cambiar el orden de los
// datos, la traducción usa %[2]s, %[1]d…
func Tf(format string, a ...any) string { return fmt.Sprintf(T(format), a...) }

// Errorf es fmt.Errorf con el formato traducido (%w sigue funcionando).
func Errorf(format string, a ...any) error { return fmt.Errorf(T(format), a...) }

// New es errors.New con el texto traducido.
func New(s string) error { return errors.New(T(s)) }

// N elige entre one (para 1) y many, los dos con %d, y los traduce.
func N(n int, one, many string) string {
	if n == 1 {
		return Tf(one, n)
	}
	return Tf(many, n)
}

// M marca un texto para traducir sin traducirlo todavía: para catálogos que
// se arman al arrancar (se traducen al mostrarlos, con T).
func M(s string) string { return s }
