// Package plan convierte lo que eligió el usuario en una lista de paquetes
// y la ejecuta.
package plan

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Ilrao/cactus/internal/catalog"
	"github.com/Ilrao/cactus/internal/distro"
	"github.com/Ilrao/cactus/internal/privilege"
	"github.com/Ilrao/cactus/internal/snapshot"
)

// Selection guarda las opciones elegidas por categoría.
type Selection map[string][]string

// Defaults arma una selección con los valores por defecto del catálogo.
func Defaults() Selection {
	s := Selection{}
	for _, c := range catalog.Categories {
		s[c.ID] = append([]string(nil), c.Defaults...)
	}
	return s
}

// Plan es lo que se va a instalar.
type Plan struct {
	Style string
	Repo  []string // paquetes de los repos oficiales
	AUR   []string // paquetes de AUR
	Notes []string // avisos para mostrar antes de instalar
}

// Build arma el plan para una selección, una distro y las GPUs detectadas.
func Build(sel Selection, d distro.Info, gpus []catalog.GPU) Plan {
	p := Plan{}
	repo, aur := map[string]bool{}, map[string]bool{}
	add := func(pkgs []catalog.Package) {
		for _, pk := range pkgs {
			if pk.Source == catalog.AUR {
				aur[pk.Name] = true
			} else {
				repo[pk.Name] = true
			}
		}
	}

	add(catalog.Base)
	for _, c := range catalog.Categories {
		for _, id := range sel[c.ID] {
			if o, ok := c.Option(id); ok {
				add(o.Packages)
			}
		}
	}
	if st := sel["style"]; len(st) > 0 {
		p.Style = st[0]
	}

	if has(sel["drivers"], "auto") {
		switch {
		case d.ID == "cachyos":
			p.Notes = append(p.Notes, "CachyOS ya maneja los drivers de video con chwd: no se tocan.")
		case len(gpus) == 0:
			p.Notes = append(p.Notes, "No se detectó ninguna placa de video: los drivers no se tocan.")
		default:
			for _, g := range gpus {
				add(catalog.DriverPackages(g))
			}
		}
	}
	if has(sel["tuna"], "claude") || has(sel["tuna"], "both") {
		p.Notes = append(p.Notes, "La API key de Claude se carga después con cactus tuna.")
	}

	p.Repo = keys(repo)
	p.AUR = keys(aur)
	return p
}

// AURHelper devuelve paru o yay si alguno está instalado.
func AURHelper() string {
	for _, h := range []string{"paru", "yay"} {
		if _, err := exec.LookPath(h); err == nil {
			return h
		}
	}
	return ""
}

// Execute instala el plan. Los paquetes de los repos y rootScript (la
// configuración del sistema) corren juntos como root, con un solo pedido de
// contraseña por pkexec. Después se instalan los de AUR como usuario.
func Execute(ctx context.Context, p Plan, rootScript string, out io.Writer) error {
	var script []string
	script = append(script, "set -e")
	if len(p.Repo) > 0 {
		fmt.Fprintf(out, "Instalando %d paquetes de los repos oficiales…\n", len(p.Repo))
		script = append(script, "pacman -S --needed --noconfirm "+strings.Join(p.Repo, " "))
	}
	if rootScript != "" {
		script = append(script, rootScript)
	}
	if len(script) > 1 {
		// Entre dos snapshots, para poder deshacer la instalación entera.
		w := snapshot.Wrap(strings.Join(script, "\n"), "cactus install")
		if err := privilege.Run(ctx, w[0], w[1:]...); err != nil {
			return fmt.Errorf("instalación como root: %w", err)
		}
	}
	if len(p.AUR) > 0 {
		helper := AURHelper()
		if helper == "" {
			fmt.Fprintf(out, "No hay paru ni yay: quedan sin instalar estos paquetes de AUR: %v\n", p.AUR)
			return nil
		}
		fmt.Fprintf(out, "Instalando %d paquetes de AUR con %s…\n", len(p.AUR), helper)
		// El helper corre como usuario; para los pasos de root usa pkexec en vez de sudo.
		args := append([]string{"--sudo", "pkexec", "-S", "--needed", "--noconfirm"}, p.AUR...)
		cmd := exec.CommandContext(ctx, helper, args...)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, out, os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("%s: %w", helper, err)
		}
	}
	return nil
}

// Save guarda la selección como JSON, para poder repetir la instalación.
func Save(sel Selection, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(sel, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

func has(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func keys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Load lee una selección guardada con Save.
func Load(path string) (Selection, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var s Selection
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, fmt.Errorf("%s está dañado: %w", path, err)
	}
	return s, nil
}
