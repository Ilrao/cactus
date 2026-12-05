package plan

import (
	"slices"
	"testing"

	"github.com/Ilrao/cactus/internal/catalog"
	"github.com/Ilrao/cactus/internal/distro"
)

var arch = distro.Info{ID: "arch", Family: distro.FamilyArch, Supported: true}
var cachy = distro.Info{ID: "cachyos", Family: distro.FamilyArch, Supported: true}

func TestBuildDefaults(t *testing.T) {
	p := Build(Defaults(), arch, []catalog.GPU{catalog.GPUAMD})
	for _, want := range []string{"niri", "zsh", "ghostty", "nautilus", "neovim", "ollama", "vulkan-radeon"} {
		if !slices.Contains(p.Repo, want) {
			t.Errorf("falta %s en %v", want, p.Repo)
		}
	}
	for _, want := range []string{"zen-browser-bin", "whisper.cpp", "piper-tts-bin"} {
		if !slices.Contains(p.AUR, want) {
			t.Errorf("falta %s en AUR %v", want, p.AUR)
		}
	}
	if p.Style != "m3-expressive" {
		t.Errorf("estilo %q", p.Style)
	}
	if !slices.IsSorted(p.Repo) {
		t.Error("los paquetes no están ordenados")
	}
}

func TestBuildNoDuplicates(t *testing.T) {
	sel := Defaults()
	sel["drivers"] = []string{"auto"}
	p := Build(sel, arch, []catalog.GPU{catalog.GPUIntel, catalog.GPUAMD})
	if n := countOf(p.Repo, "mesa"); n != 1 {
		t.Fatalf("mesa aparece %d veces", n)
	}
}

func TestBuildCachyOSSkipsDrivers(t *testing.T) {
	p := Build(Defaults(), cachy, []catalog.GPU{catalog.GPUNvidia})
	if slices.Contains(p.Repo, "nvidia-open") {
		t.Fatal("en CachyOS no se deberían tocar los drivers")
	}
	if len(p.Notes) == 0 {
		t.Fatal("falta el aviso sobre chwd")
	}
}

func TestBuildSkipDrivers(t *testing.T) {
	sel := Defaults()
	sel["drivers"] = []string{"skip"}
	p := Build(sel, arch, []catalog.GPU{catalog.GPUNvidia})
	if slices.Contains(p.Repo, "nvidia-open") {
		t.Fatal("con 'No tocar' no se instalan drivers")
	}
}

func countOf(list []string, v string) int {
	n := 0
	for _, x := range list {
		if x == v {
			n++
		}
	}
	return n
}

func TestSaveLoad(t *testing.T) {
	path := t.TempDir() + "/cactus/seleccion.json"
	want := Defaults()
	if err := Save(want, path); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range want {
		if !slices.Equal(got[k], v) {
			t.Fatalf("%s: %v != %v", k, got[k], v)
		}
	}
}
