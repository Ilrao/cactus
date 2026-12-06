package i18n

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// funcs dice qué argumentos de cada función de i18n son textos para traducir.
var funcs = map[string][]int{"T": {0}, "Tf": {0}, "Errorf": {0}, "New": {0}, "M": {0}, "N": {1, 2}}

// keys junta los textos de las llamadas a i18n en el código de Go del repo
// (sin las pruebas). Cada argumento de texto tiene que ser un literal, salvo
// en T, que también recibe lo marcado con M.
func keys(t *testing.T) map[string]string {
	t.Helper()
	root := filepath.Join("..", "..")
	out := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".git" || d.Name() == "node_modules") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		fs := token.NewFileSet()
		f, err := parser.ParseFile(fs, p, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			pkg, ok := sel.X.(*ast.Ident)
			// Adentro del paquete i18n no se cuenta (son las definiciones).
			if !ok || pkg.Name != "i18n" {
				return true
			}
			args, ok := funcs[sel.Sel.Name]
			if !ok {
				return true
			}
			for _, i := range args {
				if i >= len(call.Args) {
					continue
				}
				lit, ok := call.Args[i].(*ast.BasicLit)
				// T también traduce valores marcados antes con M
				// (i18n.T(o.Label)); las demás necesitan el literal.
				if !ok && sel.Sel.Name == "T" {
					continue
				}
				if !ok || lit.Kind != token.STRING {
					t.Errorf("%s: i18n.%s necesita un texto literal", fs.Position(call.Pos()), sel.Sel.Name)
					continue
				}
				s, err := strconv.Unquote(lit.Value)
				if err != nil {
					t.Fatal(err)
				}
				out[s] = fs.Position(lit.Pos()).String()
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

var verb = regexp.MustCompile(`%(?:\[(\d+)\])?[-+# 0]*\d*(?:\.\d+)?([a-zA-Z%])`)

// verbs devuelve, para cada dato (1, 2…), el verbo que lo muestra.
func verbs(s string) map[int]string {
	out := map[int]string{}
	next := 1
	for _, m := range verb.FindAllStringSubmatch(s, -1) {
		if m[2] == "%" {
			continue
		}
		i := next
		if m[1] != "" {
			i, _ = strconv.Atoi(m[1])
		}
		v := m[2]
		if v == "v" || v == "s" || v == "q" {
			v = "s" // equivalentes para un texto
		}
		out[i] = v
		next = i + 1
	}
	return out
}

func sameVerbs(a, b map[int]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func load(t *testing.T, l string) map[string]string {
	b, err := locales.ReadFile("locales/" + l + ".json")
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]string{}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("%s.json: %v", l, err)
	}
	return m
}

// Cada texto está traducido a cada idioma, con los mismos datos (%s, %d…
// o %[n]s), y no queda ninguna traducción que ya no se usa.
func TestI18n(t *testing.T) {
	ks := keys(t)
	if len(ks) < 100 {
		t.Fatalf("muy pocos textos para traducir (%d)", len(ks))
	}
	for _, l := range Languages[1:] {
		table := load(t, l)
		var missing []string
		for k, pos := range ks {
			v, ok := table[k]
			if !ok || strings.TrimSpace(v) == "" && strings.TrimSpace(k) != "" {
				missing = append(missing, k+"  ("+pos+")")
				continue
			}
			if !sameVerbs(verbs(k), verbs(v)) {
				t.Errorf("%s: %q → %q no tiene los mismos datos", l, k, v)
			}
		}
		slices.Sort(missing)
		for _, m := range missing {
			t.Errorf("%s: falta traducir %q", l, m)
		}
		for k := range table {
			if _, ok := ks[k]; !ok {
				t.Errorf("%s: %q ya no se usa", l, k)
			}
		}
	}
}

// Con CACTUS_I18N_DUMP=<archivo>, escribe los textos con dónde están (para
// traducir).
func TestDump(t *testing.T) {
	out := os.Getenv("CACTUS_I18N_DUMP")
	if out == "" {
		t.Skip()
	}
	type entry struct{ Key, Pos string }
	var list []entry
	for k, p := range keys(t) {
		list = append(list, entry{k, p})
	}
	slices.SortFunc(list, func(a, b entry) int { return strings.Compare(a.Pos, b.Pos) })
	b, _ := json.MarshalIndent(list, "", " ")
	os.WriteFile(out, b, 0o644)
}

func TestLangAndT(t *testing.T) {
	defer Set("es")
	if Lang() != "es" {
		t.Fatalf("en las pruebas, español: %q", Lang())
	}
	tables["en"] = map[string]string{"Hola %s": "Hello %s"}
	defer delete(tables, "en")
	Set("en_US.UTF-8")
	if got := Tf("Hola %s", "Ana"); got != "Hello Ana" {
		t.Fatal(got)
	}
	if got := T("sin traducir"); got != "sin traducir" {
		t.Fatal(got)
	}
	Set("klingon")
	if Lang() != "es" {
		t.Fatal(Lang())
	}
}

func TestDetect(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfg)
	t.Setenv("CACTUS_LANG", "")
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "pt_BR.UTF-8")
	if l := Detect(); l != "pt" {
		t.Fatalf("LANG: %q", l)
	}
	os.MkdirAll(filepath.Join(cfg, "cactus"), 0o755)
	os.WriteFile(filepath.Join(cfg, "cactus", "shell.json"), []byte(`{"language": "ja"}`), 0o644)
	if l := Detect(); l != "ja" {
		t.Fatalf("shell.json: %q", l)
	}
	t.Setenv("CACTUS_LANG", "en")
	if l := Detect(); l != "en" {
		t.Fatalf("CACTUS_LANG: %q", l)
	}
	t.Setenv("CACTUS_LANG", "")
	os.Remove(filepath.Join(cfg, "cactus", "shell.json"))
	t.Setenv("LANG", "de_DE.UTF-8")
	if l := Detect(); l != "es" {
		t.Fatalf("un idioma que no hay: %q", l)
	}
}

func TestVerbs(t *testing.T) {
	if !sameVerbs(verbs("%s tiene %d"), verbs("%[2]d に %[1]s")) {
		t.Fatal("el orden con índices tiene que valer")
	}
	if sameVerbs(verbs("%s y %d"), verbs("%d and %s")) {
		t.Fatal("cambiar el orden sin índices no vale")
	}
}
