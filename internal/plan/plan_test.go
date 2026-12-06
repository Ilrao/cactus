package plan

import (
	"slices"
	"strings"
	"testing"

	"bytes"
	"context"
	"github.com/oarpy/cactus/internal/catalog"
	"github.com/oarpy/cactus/internal/distro"
	"os"
	"os/exec"

	"github.com/oarpy/cactus/packaging"
	"path/filepath"
)

var arch = distro.Info{ID: "arch", Family: distro.FamilyArch, Supported: true}
var cachy = distro.Info{ID: "cachyos", Family: distro.FamilyArch, Supported: true}

func TestBuildDefaults(t *testing.T) {
	p := Build(Defaults(), arch, []catalog.GPU{catalog.GPUAMD})
	for _, want := range []string{"niri", "zsh", "ghostty", "neovim", "ollama", "vulkan-radeon", "whisper-cpp"} {
		if !slices.Contains(p.Repo, want) {
			t.Errorf("falta %s en %v", want, p.Repo)
		}
	}
	if !slices.Contains(p.AUR, "zen-browser-bin") {
		t.Errorf("falta zen-browser-bin en AUR %v", p.AUR)
	}
	// Piper 1.8 sale del wheel oficial y saca al piper-tts-bin viejo.
	if !slices.Contains(p.Local, "piper-tts-whl") || !slices.Equal(p.Replace, []string{"piper-tts-bin"}) {
		t.Errorf("Piper: local %v, reemplaza %v", p.Local, p.Replace)
	}
	// Ski es el gestor de archivos por defecto: paquete propio de cactus.
	if !slices.Contains(p.Local, "ski-bin") || slices.Contains(p.Repo, "nautilus") {
		t.Errorf("gestor de archivos: local %v", p.Local)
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

// Con modelo local, Ollama va con el motor de la placa de video (el paquete
// ollama solo usa el procesador), también en CachyOS.
func TestBuildOllamaGPU(t *testing.T) {
	for _, c := range []struct {
		tuna string
		d    distro.Info
		gpus []catalog.GPU
		want string
	}{
		{"both", arch, []catalog.GPU{catalog.GPUNvidia}, "ollama-cuda"},
		{"local", cachy, []catalog.GPU{catalog.GPUIntel, catalog.GPUNvidia}, "ollama-cuda"},
		{"local", arch, []catalog.GPU{catalog.GPUIntel, catalog.GPUAMD}, "ollama-vulkan"},
		{"both", arch, []catalog.GPU{catalog.GPUIntel}, "ollama-vulkan"},
		{"local", arch, nil, ""},
		{"claude", arch, []catalog.GPU{catalog.GPUNvidia}, ""},
	} {
		sel := Defaults()
		sel["tuna"] = []string{c.tuna}
		var got []string
		for _, pk := range Build(sel, c.d, c.gpus).Repo {
			if strings.HasPrefix(pk, "ollama-") {
				got = append(got, pk)
			}
		}
		if strings.Join(got, ",") != c.want {
			t.Errorf("%s %s %v: %v, se esperaba %q", c.tuna, c.d.ID, c.gpus, got, c.want)
		}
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
	path := t.TempDir() + "/cactus/selection.json"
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

func TestRootScriptOrder(t *testing.T) {
	p := Plan{Repo: []string{"niri", "tmux"}, Replace: []string{"piper-tts-bin"}}
	s := p.RootScript("systemctl enable greetd", []string{"/tmp/b/ski-bin-0.7.6-1-x86_64.pkg.tar.zst", "/tmp/it's.pkg"})
	want := []string{
		"echo '::cactus:: phase repo'",
		"pacman -S --needed --noconfirm niri tmux",
		"if pacman -Q 'piper-tts-bin' >/dev/null 2>&1; then pacman -Rdd --noconfirm 'piper-tts-bin'; fi",
		`pacman -U --needed --noconfirm '/tmp/b/ski-bin-0.7.6-1-x86_64.pkg.tar.zst' '/tmp/it'\''s.pkg'`,
		"echo '::cactus:: phase root'",
		"systemctl enable greetd",
	}
	pos := -1
	for _, w := range want {
		i := strings.Index(s, w)
		if i <= pos {
			t.Fatalf("falta o está fuera de orden %q en:\n%s", w, s)
		}
		pos = i
	}
	if strings.Contains(s, "polkit") {
		t.Fatal("el script de root no toca polkit")
	}
}

func TestBuildLocalPackages(t *testing.T) {
	sel := Defaults()
	sel["files"] = []string{"ski"}
	p := Build(sel, arch, nil)
	if !slices.Contains(p.Local, "ski-bin") || slices.Contains(p.Repo, "ski-bin") || slices.Contains(p.AUR, "ski-bin") {
		t.Fatalf("local %v", p.Local)
	}
	if !slices.Contains(p.Repo, "base-devel") {
		t.Fatal("makepkg necesita base-devel")
	}
}

// Con Direct (cactus ya es root, en cactus finish) el script de root corre
// directo con bash, sin pkexec.
func TestExecuteDirect(t *testing.T) {
	dir := t.TempDir()
	mark := filepath.Join(dir, "corrio")
	var out bytes.Buffer
	err := Execute(context.Background(), Plan{}, "touch "+mark+" && echo hola", &out, Options{Direct: true})
	if err != nil {
		t.Fatal(err, out.String())
	}
	if _, err := os.Stat(mark); err != nil || !strings.Contains(out.String(), "hola") {
		t.Fatalf("no corrió el script: %s", out.String())
	}
	if err := Execute(context.Background(), Plan{}, "exit 3", &bytes.Buffer{}, Options{Direct: true}); err == nil {
		t.Fatal("un script que falla tiene que dar error")
	}
}

// Con algún agente de código va Engram, la memoria que comparten.
func TestBuildAgentsMemory(t *testing.T) {
	sel := Defaults()
	sel["agents"] = []string{"codex", "opencode"}
	p := Build(sel, arch, nil)
	if countOf(p.AUR, "engram-bin") != 1 || countOf(p.Repo, "openai-codex") != 1 || countOf(p.Repo, "opencode") != 1 {
		t.Errorf("plan: %+v", p)
	}
	sel["agents"] = nil
	if countOf(Build(sel, arch, nil).AUR, "engram-bin") != 0 {
		t.Error("sin agentes no hace falta Engram")
	}
}

// Con la interfaz en japonés hacen falta sus letras; con otro idioma, no.
func TestBuildCJKFonts(t *testing.T) {
	for locale, want := range map[string]bool{"ja_JP": true, "es_AR": false, "": false} {
		sel := Defaults()
		if locale != "" {
			sel["language"] = []string{locale}
		}
		if got := slices.Contains(Build(sel, arch, nil).Repo, catalog.CJKFonts.Name); got != want {
			t.Errorf("%q: noto-fonts-cjk %v, quiero %v", locale, got, want)
		}
	}
}

func TestFacecamBuildsFromSource(t *testing.T) {
	sel := Defaults()
	sel["hardware"] = []string{"facecam"}
	p := Build(sel, arch, nil)
	if !slices.Equal(p.Source, []string{"facecam-vcam-git"}) || slices.Contains(p.Local, "facecam-vcam-git") {
		t.Fatalf("source %v, local %v", p.Source, p.Local)
	}
	if !slices.Equal(p.MakeDepends, []string{"rust"}) || !p.KernelHeaders || slices.Contains(p.Repo, "rust") {
		t.Fatalf("makedepends %v, headers %v", p.MakeDepends, p.KernelHeaders)
	}
	if _, err := packaging.PKGBUILD("facecam-vcam-git"); err != nil {
		t.Fatal(err)
	}

	s := p.RootScriptWith("systemctl enable greetd", []string{"/tmp/b/ski.pkg"}, SourceBuild{Dir: "/tmp/b", User: "ana", Home: "/home/ana"})
	want := []string{
		"pacman -S --needed --noconfirm ",
		`cactus_headers+=("$k-headers")`,
		"cactus_files=('/tmp/b/ski.pkg')",
		"cactus_makedeps=$(pacman -T 'rust' || true)",
		"--asdeps $cactus_makedeps",
		"::cactus:: step Compilando facecam-vcam-git",
		"(cd '/tmp/b/facecam-vcam-git' && runuser -u 'ana' -- env HOME='/home/ana' makepkg --nodeps --noconfirm --cleanbuild --force)",
		"makepkg --packagelist)",
		`pacman -U --needed --noconfirm "${cactus_files[@]}"`,
		"pacman -Rns --noconfirm $cactus_makedeps",
		"echo '::cactus:: phase root'",
		"systemctl enable greetd",
	}
	pos := -1
	for _, w := range want {
		i := strings.Index(s, w)
		if i <= pos {
			t.Fatalf("falta o está fuera de orden %q en:\n%s", w, s)
		}
		pos = i
	}
	if out, err := exec.Command("bash", "-n", "-c", s).CombinedOutput(); err != nil {
		t.Fatalf("bash -n: %v: %s", err, out)
	}
}
