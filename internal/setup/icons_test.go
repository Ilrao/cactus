package setup

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/Oarrrr/cactus/shell"
)

var (
	// icon: "x", networkIcon: {…}, symbol: "x" o function deviceIcon(…) {…}.
	iconProp = regexp.MustCompile(`\b(\w*[iI]con\w*|symbol)\s*:|function \w*[iI]con\w*\(`)
	iconOpen = regexp.MustCompile(`^\s*Icon \{`)
	nameProp = regexp.MustCompile(`^\s*name\s*:`)
	literal  = regexp.MustCompile(`"([a-z][a-z0-9_]*)"`)
	// Textos que no son nombres de íconos: comparaciones e includes().
	notIcon = regexp.MustCompile(`[!=]==\s*"[^"]*"|includes\("[^"]*"\)`)
)

// iconNames junta los nombres de íconos de Material Symbols que usa un QML:
// lo que se asigna a una propiedad icon o symbol (también en bloques de
// varias líneas) y el name de cada Icon.
func iconNames(src string) []string {
	var out []string
	inIcon, iconDepth := false, 0 // dentro de Icon { … }
	inExpr, exprDepth := false, 0 // dentro de icon: { … } o [ … ]
	for _, line := range strings.Split(src, "\n") {
		if i := strings.Index(line, "//"); i >= 0 {
			line = line[:i]
		}
		code := notIcon.ReplaceAllString(line, "")
		delta := strings.Count(code, "{") + strings.Count(code, "[") - strings.Count(code, "}") - strings.Count(code, "]")
		collect := inExpr
		switch {
		case iconOpen.MatchString(code):
			inIcon, iconDepth = true, 0
		case iconProp.MatchString(code):
			collect = true
			if delta > 0 && !inExpr {
				inExpr, exprDepth = true, 0
			}
		case inIcon && nameProp.MatchString(code):
			collect = true
		}
		if collect {
			for _, m := range literal.FindAllStringSubmatch(code, -1) {
				out = append(out, m[1])
			}
		}
		if inExpr {
			if exprDepth += delta; exprDepth <= 0 {
				inExpr = false
			}
		}
		if inIcon {
			if iconDepth += delta; iconDepth <= 0 {
				inIcon = false
			}
		}
	}
	return out
}

func TestIconNamesParser(t *testing.T) {
	src := `Item {
    readonly property string netIcon: {
        if (root.kind === "wired")
            return "lan";
        return ["wifi_1_bar", "wifi_2_bar"][n];
    }
    ItemRow {
        icon: root.on ? "bolt" : ""
        title: "no_es_icono"
    }
    Icon {
        name: "search" // "comentario"
        MouseArea {
            cursorShape: "nada"
        }
    }
}`
	got := strings.Join(iconNames(src), " ")
	if got != "lan wifi_1_bar wifi_2_bar bolt search" {
		t.Fatalf("íconos encontrados: %s", got)
	}
}

// Cada ícono que usa la shell tiene que existir en Material Symbols (en
// Rounded y en Sharp): uno mal escrito se vería como texto suelto. La lista
// sale de los .codepoints del repo google/material-design-icons.
func TestIconNames(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "shell", "preview", "data", "material-symbols.txt"))
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	for _, n := range strings.Fields(string(b)) {
		known[n] = true
	}
	used := map[string]bool{}
	fs.WalkDir(shell.Files, "cactus", func(path string, d fs.DirEntry, _ error) error {
		if d.IsDir() || filepath.Ext(path) != ".qml" {
			return nil
		}
		src, _ := shell.Files.ReadFile(path)
		for _, n := range iconNames(string(src)) {
			used[n] = true
			if !known[n] {
				t.Errorf("%s: el ícono %q no existe en Material Symbols", path, n)
			}
		}
		return nil
	})
	if len(used) < 40 {
		t.Fatalf("solo se encontraron %d íconos: el test dejó de verlos", len(used))
	}
}
