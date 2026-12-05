package system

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
	{ID: "latam", Label: "Español (Latinoamérica)", Console: "la-latin1", XKB: "latam"},
	{ID: "es", Label: "Español (España)", Console: "es", XKB: "es"},
	{ID: "us", Label: "Inglés (Estados Unidos)", Console: "us", XKB: "us"},
	{ID: "us-intl", Label: "Inglés (EE. UU., internacional con teclas muertas)", Console: "us-acentos", XKB: "us", Variant: "intl"},
	{ID: "uk", Label: "Inglés (Reino Unido)", Console: "uk", XKB: "gb"},
	{ID: "br", Label: "Portugués (Brasil)", Console: "br-abnt2", XKB: "br"},
	{ID: "pt", Label: "Portugués (Portugal)", Console: "pt-latin1", XKB: "pt"},
	{ID: "fr", Label: "Francés", Console: "fr", XKB: "fr"},
	{ID: "de", Label: "Alemán", Console: "de", XKB: "de"},
	{ID: "it", Label: "Italiano", Console: "it", XKB: "it"},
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
	{"es_AR", "Español (Argentina)", "America/Argentina/Buenos_Aires", "latam"},
	{"es_MX", "Español (México)", "America/Mexico_City", "latam"},
	{"es_CL", "Español (Chile)", "America/Santiago", "latam"},
	{"es_CO", "Español (Colombia)", "America/Bogota", "latam"},
	{"es_UY", "Español (Uruguay)", "America/Montevideo", "latam"},
	{"es_PE", "Español (Perú)", "America/Lima", "latam"},
	{"es_ES", "Español (España)", "Europe/Madrid", "es"},
	{"en_US", "Inglés (Estados Unidos)", "America/New_York", "us"},
	{"en_GB", "Inglés (Reino Unido)", "Europe/London", "uk"},
	{"pt_BR", "Portugués (Brasil)", "America/Sao_Paulo", "br"},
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
