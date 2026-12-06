package system

import (
	"strings"

	"github.com/oarpy/cactus/internal/i18n"
)

// Keyboard es una distribución de teclado. La consola (y archinstall) usan
// un nombre de keymap; Niri usa el nombre de XKB.
type Keyboard struct {
	ID      string // ID estable que se guarda en la selección
	Label   string
	Console string // keymap de consola, para archinstall
	XKB     string // layout de XKB, para Niri
	Variant string // variante de XKB, si hace falta
}

// Keyboards son las distribuciones que ofrece el instalador.
var Keyboards = []Keyboard{
	{ID: "latam", Label: i18n.M("Español (Latinoamérica)"), Console: "la-latin1", XKB: "latam"},
	{ID: "es", Label: i18n.M("Español (España)"), Console: "es", XKB: "es"},
	{ID: "us", Label: i18n.M("Inglés (Estados Unidos)"), Console: "us", XKB: "us"},
	{ID: "us-intl", Label: i18n.M("Inglés (EE. UU., internacional con teclas muertas)"), Console: "us-acentos", XKB: "us", Variant: "intl"},
	{ID: "uk", Label: i18n.M("Inglés (Reino Unido)"), Console: "uk", XKB: "gb"},
	{ID: "br", Label: i18n.M("Portugués (Brasil)"), Console: "br-abnt2", XKB: "br"},
	{ID: "pt", Label: i18n.M("Portugués (Portugal)"), Console: "pt-latin1", XKB: "pt"},
	{ID: "fr", Label: i18n.M("Francés"), Console: "fr", XKB: "fr"},
	{ID: "de", Label: i18n.M("Alemán"), Console: "de", XKB: "de"},
	{ID: "it", Label: i18n.M("Italiano"), Console: "it", XKB: "it"},
	{ID: "jp", Label: i18n.M("Japonés"), Console: "jp106", XKB: "jp"},
}

// KeyboardByID busca una distribución.
func KeyboardByID(id string) (Keyboard, bool) {
	for _, k := range Keyboards {
		if k.ID == id {
			return k, true
		}
	}
	return Keyboard{}, false
}

// Language es un idioma del sistema, con la zona horaria más probable.
type Language struct {
	Locale   string // es_AR
	Label    string
	Timezone string
	Keyboard string // ID de Keyboard sugerido
}

// Languages son los idiomas que ofrece el instalador.
var Languages = []Language{
	{"es_AR", i18n.M("Español (Argentina)"), "America/Argentina/Buenos_Aires", "latam"},
	{"es_MX", i18n.M("Español (México)"), "America/Mexico_City", "latam"},
	{"es_CL", i18n.M("Español (Chile)"), "America/Santiago", "latam"},
	{"es_CO", i18n.M("Español (Colombia)"), "America/Bogota", "latam"},
	{"es_UY", i18n.M("Español (Uruguay)"), "America/Montevideo", "latam"},
	{"es_PE", i18n.M("Español (Perú)"), "America/Lima", "latam"},
	{"es_ES", i18n.M("Español (España)"), "Europe/Madrid", "es"},
	{"en_US", i18n.M("Inglés (Estados Unidos)"), "America/New_York", "us"},
	{"en_GB", i18n.M("Inglés (Reino Unido)"), "Europe/London", "uk"},
	{"pt_BR", i18n.M("Portugués (Brasil)"), "America/Sao_Paulo", "br"},
	{"pt_PT", i18n.M("Portugués (Portugal)"), "Europe/Lisbon", "pt"},
	{"ja_JP", i18n.M("Japonés (Japón)"), "Asia/Tokyo", "jp"},
}

// UILanguages son los idiomas de la interfaz de cactus (la shell, Ajustes,
// la pantalla de inicio). El resto queda en español.
var UILanguages = []string{"es", "en", "pt", "ja"}

// UILanguage elige el idioma de la interfaz para un locale (es_AR,
// en_US.UTF-8, ja_JP…): el de sus dos primeras letras si cactus lo tiene;
// si no, español.
func UILanguage(locale string) string {
	l := strings.ToLower(locale)
	if i := strings.IndexAny(l, "_.@-"); i >= 0 {
		l = l[:i]
	}
	for _, u := range UILanguages {
		if l == u {
			return u
		}
	}
	return "es"
}

// LanguageByLocale busca un idioma.
func LanguageByLocale(loc string) (Language, bool) {
	for _, l := range Languages {
		if l.Locale == loc {
			return l, true
		}
	}
	return Language{}, false
}
