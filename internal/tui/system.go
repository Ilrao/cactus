package tui

import (
	"strings"

	"github.com/Oarrrr/cactus/internal/catalog"
	"github.com/Oarrrr/cactus/internal/plan"
	"github.com/Oarrrr/cactus/internal/system"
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
	c := catalog.Category{ID: "language", Title: "Idioma", Help: "El idioma del sistema y el formato de fechas y números.", Defaults: []string{"es_AR"}}
	for _, l := range system.Languages {
		c.Options = append(c.Options, catalog.Option{ID: l.Locale, Label: l.Label})
	}
	return c
}

func keyboardCategory() catalog.Category {
	c := catalog.Category{ID: "keyboard", Title: "Teclado", Help: "Se usa en la consola y en Niri.", Defaults: []string{"latam"}}
	for _, k := range system.Keyboards {
		c.Options = append(c.Options, catalog.Option{ID: k.ID, Label: k.Label})
	}
	return c
}

func timezoneCategory(zones []string) catalog.Category {
	c := catalog.Category{ID: "timezone", Title: "Zona horaria", Help: "Escribí para buscar, por ejemplo: buenos.", Filter: true, Defaults: []string{"America/Argentina/Buenos_Aires"}}
	for _, z := range zones {
		c.Options = append(c.Options, catalog.Option{ID: z, Label: strings.ReplaceAll(z, "_", " ")})
	}
	return c
}

func diskCategory(disks []system.Disk) catalog.Category {
	c := catalog.Category{ID: "disk", Title: "Disco", Help: "Se borra todo lo que tenga el disco elegido."}
	for _, d := range disks {
		label := d.Model
		if label == "" {
			label = "Disco sin nombre"
		}
		desc := d.Path
		if d.Transport != "" {
			desc += ", " + strings.ToUpper(d.Transport)
		}
		if d.Removable {
			desc += ", extraíble"
		}
		c.Options = append(c.Options, catalog.Option{ID: d.Path, Label: label + " (" + d.SizeLabel() + ")", Desc: desc})
	}
	return c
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
		items = append(items, item{kind: itemHeader, title: "Sistema"})
		addCat(languageCategory())
		addCat(keyboardCategory())
		addCat(timezoneCategory(opts.Timezones))
		addCat(diskCategory(opts.Disks))
		items = append(items,
			item{kind: itemText, field: fieldHostname, title: "Nombre del equipo"},
			item{kind: itemText, field: fieldUsername, title: "Usuario"},
			item{kind: itemText, field: fieldPassword, title: "Contraseña"},
			item{kind: itemHeader, title: "Escritorio"},
		)
	} else {
		addCat(keyboardCategory())
	}
	for _, c := range catalog.Categories {
		addCat(c)
	}
	items = append(items, item{kind: itemInstall, title: "Instalar"})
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

// applyLanguage sugiere teclado y zona horaria al elegir idioma, salvo que
// el usuario ya los haya cambiado a mano.
func (m *Model) applyLanguage(locale string) {
	l, ok := system.LanguageByLocale(locale)
	if !ok {
		return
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
		out = append(out, "disco")
	}
	if len(m.sel[fieldUsername]) == 0 {
		out = append(out, "usuario")
	}
	if m.password == "" {
		out = append(out, "contraseña")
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
