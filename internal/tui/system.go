package tui

import (
	"strings"

	"github.com/oarpy/cactus/internal/catalog"
	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/plan"
	"github.com/oarpy/cactus/internal/system"
)

// Options configura la TUI según el modo de instalación.
type Options struct {
	// Fresh es la instalación limpia desde el ISO: agrega idioma, zona
	// horaria, disco, nombre del equipo y usuario.
	Fresh     bool
	Disks     []system.Disk
	Timezones []string
}

// Campos de texto de la instalación limpia.
const (
	fieldHostname = "hostname"
	fieldUsername = "username"
	fieldPassword = "password"
)

func languageCategory() catalog.Category {
	c := catalog.Category{ID: "language", Title: i18n.M("Idioma"), Help: i18n.M("El idioma del sistema y el formato de fechas y números."), Defaults: []string{defaultLocale()}}
	for _, l := range system.Languages {
		c.Options = append(c.Options, catalog.Option{ID: l.Locale, Label: l.Label})
	}
	return c
}

func keyboardCategory() catalog.Category {
	c := catalog.Category{ID: "keyboard", Title: i18n.M("Teclado"), Help: i18n.M("Se usa en la consola y en Niri."), Defaults: []string{"latam"}}
	for _, k := range system.Keyboards {
		c.Options = append(c.Options, catalog.Option{ID: k.ID, Label: k.Label})
	}
	return c
}

func timezoneCategory(zones []string) catalog.Category {
	c := catalog.Category{ID: "timezone", Title: i18n.M("Zona horaria"), Help: i18n.M("Escribí para buscar, por ejemplo: buenos."), Filter: true, Defaults: []string{"America/Argentina/Buenos_Aires"}}
	for _, z := range zones {
		c.Options = append(c.Options, catalog.Option{ID: z, Label: strings.ReplaceAll(z, "_", " ")})
	}
	return c
}

func diskCategory(disks []system.Disk) catalog.Category {
	c := catalog.Category{ID: "disk", Title: i18n.M("Disco"), Help: i18n.M("Se borra todo lo que tenga el disco elegido.")}
	for _, d := range disks {
		label := d.Model
		if label == "" {
			label = i18n.T("Disco sin nombre")
		}
		desc := d.Path
		if d.Transport != "" {
			desc += ", " + strings.ToUpper(d.Transport)
		}
		if d.Removable {
			desc += ", " + i18n.T("extraíble")
		}
		c.Options = append(c.Options, catalog.Option{ID: d.Path, Label: label + " (" + d.SizeLabel() + ")", Desc: desc})
	}
	return c
}

// defaultLocale es el idioma que viene elegido en la instalación limpia: el
// primero de system.Languages en el idioma de la interfaz (en_US si cactus
// arrancó en inglés), o es_AR.
func defaultLocale() string {
	if lang := i18n.Lang(); lang != "es" {
		for _, l := range system.Languages {
			if system.UILanguage(l.Locale) == lang {
				return l.Locale
			}
		}
	}
	return "es_AR"
}

// buildCategories arma las categorías y la lista de filas del menú.
func buildItems(opts Options) ([]catalog.Category, []item) {
	var cats []catalog.Category
	var items []item
	addCat := func(c catalog.Category) {
		cats = append(cats, c)
		items = append(items, item{kind: itemCategory, cat: len(cats) - 1})
	}
	if opts.Fresh {
		items = append(items, item{kind: itemHeader, title: i18n.M("Sistema")})
		addCat(languageCategory())
		addCat(keyboardCategory())
		addCat(timezoneCategory(opts.Timezones))
		addCat(diskCategory(opts.Disks))
		items = append(items,
			item{kind: itemText, field: fieldHostname, title: i18n.M("Nombre del equipo")},
			item{kind: itemText, field: fieldUsername, title: i18n.M("Usuario")},
			item{kind: itemText, field: fieldPassword, title: i18n.M("Contraseña")},
			item{kind: itemHeader, title: i18n.M("Escritorio")},
		)
	} else {
		addCat(keyboardCategory())
	}
	for _, c := range catalog.Categories {
		addCat(c)
	}
	items = append(items, item{kind: itemInstall, title: i18n.M("Instalar")})
	return cats, items
}

// withDefaults completa en la selección lo que falte con los valores por
// defecto de las categorías y de los campos de texto.
func withDefaults(sel plan.Selection, cats []catalog.Category, fresh bool) plan.Selection {
	out := cloneSel(sel)
	for _, c := range cats {
		if _, ok := out[c.ID]; !ok {
			out[c.ID] = append([]string(nil), c.Defaults...)
		}
	}
	if fresh {
		if _, ok := out[fieldHostname]; !ok {
			out[fieldHostname] = []string{"cactus"}
		}
	}
	return out
}

// applyLanguage pasa la TUI al idioma elegido y sugiere teclado y zona
// horaria, salvo que el usuario ya los haya cambiado a mano.
func (m *Model) applyLanguage(locale string) {
	l, ok := system.LanguageByLocale(locale)
	if !ok {
		return
	}
	i18n.Set(system.UILanguage(locale))
	// Los nombres de los discos se arman con texto ("Disco sin nombre",
	// "extraíble"): se vuelven a armar en el idioma nuevo.
	for i, c := range m.cats {
		if c.ID == "disk" {
			m.cats[i] = diskCategory(m.opts.Disks)
		}
	}
	if !m.touched["keyboard"] {
		m.sel["keyboard"] = []string{l.Keyboard}
	}
	if !m.touched["timezone"] {
		m.sel["timezone"] = []string{l.Timezone}
	}
}

// missing devuelve lo que falta completar antes de instalar.
func (m Model) missing() []string {
	if !m.opts.Fresh {
		return nil
	}
	var out []string
	if len(m.sel["disk"]) == 0 {
		out = append(out, i18n.T("disco"))
	}
	if len(m.sel[fieldUsername]) == 0 {
		out = append(out, i18n.T("usuario"))
	}
	if m.password == "" {
		out = append(out, i18n.T("contraseña"))
	}
	return out
}

func (m Model) diskByPath(p string) (system.Disk, bool) {
	for _, d := range m.opts.Disks {
		if d.Path == p {
			return d, true
		}
	}
	return system.Disk{}, false
}
