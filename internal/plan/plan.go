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
	"os/user"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"

	"github.com/oarpy/cactus/internal/catalog"
	"github.com/oarpy/cactus/internal/distro"
	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/privilege"
	"github.com/oarpy/cactus/internal/snapshot"
	"github.com/oarpy/cactus/packaging"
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
	Local []string // paquetes con PKGBUILD propio de cactus (packaging/)
	// Replace son paquetes viejos que chocan con los nuevos: se sacan, si
	// están, antes de instalar los compilados.
	Replace []string
	Notes   []string // avisos para mostrar antes de instalar
}

// Build arma el plan para una selección, una distro y las GPUs detectadas.
func Build(sel Selection, d distro.Info, gpus []catalog.GPU) Plan {
	p := Plan{}
	repo, aur, local := map[string]bool{}, map[string]bool{}, map[string]bool{}
	replace := map[string]bool{}
	add := func(pkgs []catalog.Package) {
		for _, pk := range pkgs {
			for _, old := range pk.Replaces {
				replace[old] = true
			}
			switch pk.Source {
			case catalog.AUR:
				aur[pk.Name] = true
			case catalog.Local:
				local[pk.Name] = true
			default:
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
			p.Notes = append(p.Notes, i18n.T("CachyOS ya maneja los drivers de video con chwd: no se tocan."))
		case len(gpus) == 0:
			p.Notes = append(p.Notes, i18n.T("No se detectó ninguna placa de video: los drivers no se tocan."))
		default:
			for _, g := range gpus {
				add(catalog.DriverPackages(g))
			}
		}
	}
	// El modelo local de Tuna en la GPU (los drivers no lo traen, ni chwd).
	if has(sel["tuna"], "local") || has(sel["tuna"], "both") {
		add(catalog.OllamaGPUPackages(gpus))
	}
	if has(sel["tuna"], "claude") || has(sel["tuna"], "both") {
		p.Notes = append(p.Notes, i18n.T("La API key de Claude se carga después con cactus tuna."))
	}

	// La interfaz en japonés necesita sus letras.
	if l := sel["language"]; len(l) > 0 && strings.HasPrefix(l[0], "ja") {
		add([]catalog.Package{catalog.CJKFonts})
	}

	// Los agentes de código comparten la memoria de Engram.
	if len(sel["agents"]) > 0 {
		add([]catalog.Package{catalog.Engram})
	}

	p.Repo = keys(repo)
	p.AUR = keys(aur)
	p.Local = keys(local)
	p.Replace = keys(replace)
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

// Marker empieza las líneas que lee el seguidor de progreso (el mismo valor
// que progress.Marker; no se importa para no atar plan a la TUI).
const Marker = "::cactus::"

// Options son los datos de Execute que no salen del plan.
type Options struct {
	// BeforeAuth se llama justo antes de pedir la contraseña (por ejemplo,
	// para que la pantalla de progreso suelte la terminal y se vea el
	// pedido). El primer aviso que imprime el paso de root marca que ya se
	// autenticó.
	BeforeAuth func()
	// Direct: cactus ya corre como root (cactus finish, dentro del sistema
	// nuevo en la instalación limpia). El paso de root corre directo, sin
	// pkexec ni snapshots (no hay nada que deshacer en un sistema recién
	// instalado), y lo que se compila lo compila BuildAs.
	Direct bool
	// BuildAs es el usuario que compila los paquetes de AUR cuando cactus
	// corre como root (makepkg no compila como root).
	BuildAs *user.User
}

// RootScript arma lo que corre como root, en orden: el aviso de que ya se
// pasó la contraseña, los paquetes de los repos, los compilados (files) y
// la configuración del sistema.
func (p Plan) RootScript(rootScript string, files []string) string {
	script := []string{"set -e", "echo '" + Marker + " phase repo'"}
	if len(p.Repo) > 0 {
		script = append(script, "pacman -S --needed --noconfirm "+strings.Join(p.Repo, " "))
	}
	for _, old := range p.Replace {
		// Sin dependencias (-dd): lo que dependía del viejo lo cubre el nuevo,
		// que lo provee.
		q := shellJoin([]string{old})
		script = append(script, "if pacman -Q "+q+" >/dev/null 2>&1; then pacman -Rdd --noconfirm "+q+"; fi")
	}
	if len(files) > 0 {
		// pacman -U baja de los repos las dependencias que falten.
		script = append(script, "pacman -U --needed --noconfirm "+shellJoin(files))
	}
	script = append(script, "echo '"+Marker+" phase root'")
	if rootScript != "" {
		script = append(script, rootScript)
	}
	return strings.Join(script, "\n")
}

func shellJoin(args []string) string {
	q := make([]string, len(args))
	for i, a := range args {
		q[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
	}
	return strings.Join(q, " ")
}

// Execute instala el plan con un solo pedido de contraseña. Primero compila
// como usuario los paquetes de AUR y los propios de cactus (makepkg no
// necesita root); después, en un solo pkexec, instala los de los repos, los
// compilados y la configuración del sistema. Todo lo que imprimen va a out,
// con avisos para el seguidor de progreso.
func Execute(ctx context.Context, p Plan, rootScript string, out io.Writer, o Options) error {
	dir, err := os.MkdirTemp("", "cactus-build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if o.BuildAs != nil {
		if err := chownTo(dir, o.BuildAs); err != nil {
			return err
		}
	}

	var files []string
	if n := len(p.AUR) + len(p.Local); n > 0 {
		if _, err := exec.LookPath("fakeroot"); err != nil {
			return i18n.Errorf("para compilar los paquetes de AUR falta base-devel: instalalo con pkexec pacman -S base-devel y volvé a correr cactus install")
		}
		fmt.Fprintln(out, Marker+" phase aur")
		fmt.Fprintf(out, "%s steps %d\n", Marker, n)
		build := func(name string, pkgbuild []byte) error {
			fmt.Fprintf(out, "%s step Compilando %s\n", Marker, name)
			built, err := BuildPackageAs(ctx, out, filepath.Join(dir, name), name, pkgbuild, o.BuildAs)
			if err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			files = append(files, built...)
			fmt.Fprintln(out, Marker+" step-done")
			return nil
		}
		for _, name := range p.AUR {
			if err := build(name, nil); err != nil {
				return err
			}
		}
		for _, name := range p.Local {
			pkgbuild, err := packaging.PKGBUILD(name)
			if err != nil {
				return i18n.Errorf("no hay PKGBUILD para %s: %w", name, err)
			}
			if err := build(name, pkgbuild); err != nil {
				return err
			}
		}
	}

	if o.Direct {
		c := exec.CommandContext(ctx, "bash", "-c", p.RootScript(rootScript, files))
		c.Stdout, c.Stderr = out, out
		if err := c.Run(); err != nil {
			return i18n.Errorf("instalación como root: %w", err)
		}
		return nil
	}
	if o.BeforeAuth != nil {
		o.BeforeAuth()
	}
	// Entre dos snapshots, para poder deshacer la instalación entera.
	w := snapshot.Wrap(p.RootScript(rootScript, files), "cactus install")
	if err := privilege.RunTo(ctx, out, w[0], w[1:]...); err != nil {
		return i18n.Errorf("instalación como root: %w", err)
	}
	return nil
}

// BuildPackage compila un paquete con makepkg en dir, como usuario, y devuelve los
// archivos que dejó. Con pkgbuild nil baja la receta de AUR con git. No
// revisa dependencias (-d): los paquetes del catálogo son binarios ya
// compilados, y pacman -U instala sus dependencias después.
func BuildPackage(ctx context.Context, out io.Writer, dir, name string, pkgbuild []byte) ([]string, error) {
	return BuildPackageAs(ctx, out, dir, name, pkgbuild, nil)
}

// BuildPackageAs es BuildPackage como otro usuario (as), para cuando
// cactus corre como root. Con as nil, como el usuario actual.
func BuildPackageAs(ctx context.Context, out io.Writer, dir, name string, pkgbuild []byte, as *user.User) ([]string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	if as != nil {
		if err := chownTo(dir, as); err != nil {
			return nil, err
		}
	}
	asUser := func(c *exec.Cmd) *exec.Cmd {
		if as != nil {
			c.SysProcAttr, c.Env = Credential(as)
		}
		return c
	}
	run := func(c *exec.Cmd) error {
		c.Dir, c.Stdout, c.Stderr = dir, out, out
		return asUser(c).Run()
	}
	if pkgbuild == nil {
		if err := run(exec.CommandContext(ctx, "git", "clone", "--depth", "1", "https://aur.archlinux.org/"+name+".git", ".")); err != nil {
			return nil, err
		}
	} else if err := os.WriteFile(filepath.Join(dir, "PKGBUILD"), pkgbuild, 0o644); err != nil {
		return nil, err
	} else if as != nil {
		if err := chownTo(filepath.Join(dir, "PKGBUILD"), as); err != nil {
			return nil, err
		}
	}
	if err := run(exec.CommandContext(ctx, "makepkg", "--nodeps", "--noconfirm", "--cleanbuild", "--force")); err != nil {
		return nil, fmt.Errorf("makepkg: %w", err)
	}
	c := asUser(exec.CommandContext(ctx, "makepkg", "--packagelist"))
	c.Dir = dir
	list, err := c.Output()
	if err != nil {
		return nil, fmt.Errorf("makepkg --packagelist: %w", err)
	}
	var files []string
	for _, f := range strings.Fields(string(list)) {
		if _, err := os.Stat(f); err == nil && !strings.Contains(filepath.Base(f), "-debug-") {
			files = append(files, f)
		}
	}
	if len(files) == 0 {
		return nil, i18n.New("makepkg no dejó ningún paquete")
	}
	return files, nil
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
		return nil, i18n.Errorf("%s está dañado: %w", path, err)
	}
	return s, nil
}

// Credential arma lo necesario para correr un programa como otro usuario
// desde root: sus ids y grupos, y un entorno con su HOME.
func Credential(u *user.User) (*syscall.SysProcAttr, []string) {
	uid, _ := strconv.ParseUint(u.Uid, 10, 32)
	gid, _ := strconv.ParseUint(u.Gid, 10, 32)
	var groups []uint32
	if ids, err := u.GroupIds(); err == nil {
		for _, id := range ids {
			if g, err := strconv.ParseUint(id, 10, 32); err == nil {
				groups = append(groups, uint32(g))
			}
		}
	}
	attr := &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: uint32(uid), Gid: uint32(gid), Groups: groups}}
	env := []string{
		"HOME=" + u.HomeDir,
		"USER=" + u.Username,
		"LOGNAME=" + u.Username,
		"PATH=" + u.HomeDir + "/.local/bin:/usr/local/bin:/usr/bin:/bin",
		"LANG=" + firstNonEmpty(os.Getenv("LANG"), "C.UTF-8"),
	}
	return attr, env
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if s != "" {
			return s
		}
	}
	return ""
}

// chownTo deja path (y lo que tenga adentro) a nombre de u.
func chownTo(path string, u *user.User) error {
	uid, _ := strconv.Atoi(u.Uid)
	gid, _ := strconv.Atoi(u.Gid)
	return filepath.Walk(path, func(p string, _ os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		return os.Lchown(p, uid, gid)
	})
}
