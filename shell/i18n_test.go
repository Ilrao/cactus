package shell

import (
	"encoding/json"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const lit = `"((?:[^"\\]|\\.)*)"`

var (
	trCall   = regexp.MustCompile(`I18n\.tr\(\s*` + lit + `\s*\)`)
	nCall    = regexp.MustCompile(`I18n\.n\([^,()]*(?:\([^()]*\))?[^,()]*,\s*` + lit + `\s*,\s*` + lit + `\s*\)`)
	dynBlock = regexp.MustCompile(`(?s)readonly property var dynamic: \[(.*?)\]`)
	dynItem  = regexp.MustCompile(lit)
	argRef   = regexp.MustCompile(`%[1-9]`)
)

func unquote(t *testing.T, s string) string {
	t.Helper()
	u, err := strconv.Unquote(`"` + s + `"`)
	if err != nil {
		t.Fatalf("texto mal escrito %q: %v", s, err)
	}
	return u
}

// i18nKeys son los textos que pasan por I18n.tr e I18n.n en los QML, más
// los que llegan de afuera (I18n.dynamic).
func i18nKeys(t *testing.T) map[string]string {
	keys := map[string]string{}
	err := fs.WalkDir(Files, "cactus", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".qml" {
			return err
		}
		b, _ := Files.ReadFile(path)
		src := string(b)
		for _, m := range trCall.FindAllStringSubmatch(src, -1) {
			keys[unquote(t, m[1])] = path
		}
		for _, m := range nCall.FindAllStringSubmatch(src, -1) {
			keys[unquote(t, m[1])] = path
			keys[unquote(t, m[2])] = path
		}
		if m := dynBlock.FindStringSubmatch(src); m != nil {
			for _, d := range dynItem.FindAllStringSubmatch(m[1], -1) {
				keys[unquote(t, d[1])] = path
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return keys
}

// i18nTable lee common/i18n/<lang>.js: `var strings = {…};` con un objeto
// que también es JSON.
func i18nTable(t *testing.T, lang string) map[string]string {
	b, err := Files.ReadFile("cactus/common/i18n/" + lang + ".js")
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	i := strings.Index(src, "var strings = ")
	j := strings.LastIndex(src, ";")
	if i < 0 || j < i {
		t.Fatalf("%s.js: falta `var strings = {…};`", lang)
	}
	table := map[string]string{}
	if err := json.Unmarshal([]byte(src[i+len("var strings = "):j]), &table); err != nil {
		t.Fatalf("%s.js no es JSON válido: %v", lang, err)
	}
	return table
}

// Cada texto de la shell tiene que estar traducido a cada idioma, con los
// mismos %1, %2…, y no tiene que quedar ninguna traducción que ya no se usa.
func TestI18n(t *testing.T) {
	keys := i18nKeys(t)
	if len(keys) < 100 {
		t.Fatalf("muy pocos textos para traducir (%d): ¿cambió I18n.tr?", len(keys))
	}
	for _, lang := range []string{"en", "pt", "ja"} {
		table := i18nTable(t, lang)
		var missing []string
		for k, path := range keys {
			v, ok := table[k]
			if !ok || strings.TrimSpace(v) == "" {
				missing = append(missing, k+"  ("+path+")")
				continue
			}
			a, b := argRef.FindAllString(k, -1), argRef.FindAllString(v, -1)
			slices.Sort(a)
			slices.Sort(b)
			if !slices.Equal(a, b) {
				t.Errorf("%s: %q → %q no tiene los mismos %%N", lang, k, v)
			}
		}
		slices.Sort(missing)
		for _, m := range missing {
			t.Errorf("%s: falta traducir %q", lang, m)
		}
		for k := range table {
			if _, ok := keys[k]; !ok {
				t.Errorf("%s: %q ya no se usa", lang, k)
			}
		}
	}
}
