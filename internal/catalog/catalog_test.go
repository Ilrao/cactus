package catalog

import "testing"

// Las apps que necesitan XWayland no pueden estar en el catálogo.
var notWayland = map[string]bool{"krita": true, "onlyoffice-bin": true, "xorg-xwayland": true, "xwayland-satellite": true}

func TestCatalogConsistency(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range Categories {
		if seen[c.ID] {
			t.Fatalf("categoría repetida: %s", c.ID)
		}
		seen[c.ID] = true
		if !c.Multi && len(c.Defaults) > 1 {
			t.Errorf("%s: una categoría simple no puede tener varios valores por defecto", c.ID)
		}
		ids := map[string]bool{}
		for _, o := range c.Options {
			if ids[o.ID] {
				t.Errorf("%s: opción repetida %s", c.ID, o.ID)
			}
			ids[o.ID] = true
			for _, p := range o.Packages {
				if notWayland[p.Name] {
					t.Errorf("%s/%s: %s necesita XWayland", c.ID, o.ID, p.Name)
				}
			}
		}
		for _, d := range c.Defaults {
			if !ids[d] {
				t.Errorf("%s: el valor por defecto %s no existe", c.ID, d)
			}
		}
	}
	for _, p := range Base {
		if notWayland[p.Name] {
			t.Errorf("base: %s necesita XWayland", p.Name)
		}
	}
}
