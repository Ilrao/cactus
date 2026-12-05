package tuna

import (
	"bufio"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// App es una aplicación instalada, leída de su archivo .desktop.
type App struct {
	ID       string // nombre del archivo sin .desktop
	Name     string
	Generic  string
	Keywords []string
	Exec     []string // comando ya sin los códigos de campo (%f, %U…)
	Terminal bool
}

// AppDirs devuelve las carpetas de .desktop en orden de prioridad: las del
// usuario primero, así un acceso propio (como el de Android Studio con
// Wayland) pisa al del sistema.
func AppDirs(home string) []string {
	dirs := []string{filepath.Join(home, ".local", "share", "applications")}
	data := os.Getenv("XDG_DATA_DIRS")
	if data == "" {
		data = "/usr/local/share:/usr/share"
	}
	for _, d := range strings.Split(data, ":") {
		if d != "" {
			dirs = append(dirs, filepath.Join(d, "applications"))
		}
	}
	return dirs
}

// LoadApps lee las apps visibles de las carpetas dadas.
func LoadApps(dirs []string) []App {
	seen := map[string]bool{}
	var apps []App
	for _, dir := range dirs {
		files, _ := filepath.Glob(filepath.Join(dir, "*.desktop"))
		sort.Strings(files)
		for _, f := range files {
			id := strings.TrimSuffix(filepath.Base(f), ".desktop")
			if seen[id] {
				continue
			}
			seen[id] = true
			if a, ok := parseDesktop(f, id); ok {
				apps = append(apps, a)
			}
		}
	}
	return apps
}

func parseDesktop(path, id string) (App, bool) {
	f, err := os.Open(path)
	if err != nil {
		return App{}, false
	}
	defer f.Close()
	a := App{ID: id}
	inEntry, hidden := false, false
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		l := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(l, "[") {
			inEntry = l == "[Desktop Entry]"
			continue
		}
		if !inEntry {
			continue
		}
		k, v, ok := strings.Cut(l, "=")
		if !ok {
			continue
		}
		switch k {
		case "Name":
			a.Name = v
		case "GenericName":
			a.Generic = v
		case "Keywords":
			a.Keywords = strings.FieldsFunc(v, func(r rune) bool { return r == ';' })
		case "Exec":
			a.Exec = execArgs(v)
		case "Terminal":
			a.Terminal = v == "true"
		case "NoDisplay", "Hidden":
			hidden = hidden || v == "true"
		case "Type":
			hidden = hidden || v != "Application"
		}
	}
	return a, !hidden && a.Name != "" && len(a.Exec) > 0
}

// execArgs separa la línea Exec en argumentos (con comillas dobles) y saca
// los códigos de campo de la especificación de .desktop.
func execArgs(line string) []string {
	var args []string
	var cur strings.Builder
	inQuote, escaped, has := false, false, false
	for _, r := range line {
		switch {
		case escaped:
			cur.WriteRune(r)
			escaped = false
		case r == '\\':
			escaped = true
		case r == '"':
			inQuote, has = !inQuote, true
		case r == ' ' && !inQuote:
			if cur.Len() > 0 || has {
				args = append(args, cur.String())
			}
			cur.Reset()
			has = false
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 || has {
		args = append(args, cur.String())
	}
	var out []string
	for _, a := range args {
		if len(a) == 2 && a[0] == '%' {
			continue // %f %F %u %U %i %c %k…
		}
		out = append(out, strings.ReplaceAll(a, "%%", "%"))
	}
	return out
}

func normalize(s string) string {
	s = strings.ToLower(s)
	r := strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "-", " ", "_", " ", ".", " ")
	return strings.Join(strings.Fields(r.Replace(s)), " ")
}

// FindApps ordena las apps por cuánto se parecen al pedido. Devuelve solo
// las que tienen algún parecido.
func FindApps(apps []App, query string) []App {
	q := normalize(query)
	if q == "" {
		return nil
	}
	type scored struct {
		app   App
		score int
	}
	var res []scored
	for _, a := range apps {
		name, id := normalize(a.Name), normalize(a.ID)
		s := 0
		switch {
		case name == q || id == q:
			s = 100
		case strings.HasPrefix(name, q) || strings.HasPrefix(id, q):
			s = 80
		case strings.Contains(name, q) || strings.Contains(id, q):
			s = 60
		default:
			for _, k := range append(a.Keywords, a.Generic) {
				if k != "" && strings.Contains(normalize(k), q) {
					s = 40
					break
				}
			}
			if s == 0 {
				// todas las palabras del pedido aparecen en el nombre
				all := true
				for _, w := range strings.Fields(q) {
					if !strings.Contains(name+" "+id, w) {
						all = false
						break
					}
				}
				if all {
					s = 50
				}
			}
		}
		if s > 0 {
			res = append(res, scored{a, s})
		}
	}
	sort.SliceStable(res, func(i, j int) bool { return res[i].score > res[j].score })
	out := make([]App, len(res))
	for i, r := range res {
		out[i] = r.app
	}
	return out
}
