// Package pkgsearch busca paquetes en los repos oficiales y en AUR, como el
// menú de instalar de Omarchy, y los instala.
package pkgsearch

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/oarpy/cactus/internal/i18n"
)

// Package es un resultado de búsqueda.
type Package struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
	Source      string `json:"source"` // "repo" o "aur"
	Repo        string `json:"repo"`   // extra, core, cachyos… ("aur" para AUR)
	Installed   bool   `json:"installed"`
	// X11 marca los paquetes que son de X11: cactus no los instala salvo
	// que se pida explícitamente (regla del proyecto: solo Wayland).
	X11 bool `json:"x11"`
}

// MinQuery es el largo mínimo de búsqueda: AUR rechaza búsquedas más cortas.
const MinQuery = 2

var x11Names = regexp.MustCompile(`^(xorg-.*|xf86-.*|xterm|xclip|xsel|xdotool|xwayland-satellite|lightdm|i3-wm|openbox|xfwm4|xcompmgr|picom)$`)

// IsX11 dice si un paquete es claramente de X11.
func IsX11(name string) bool { return x11Names.MatchString(name) }

// Searcher busca paquetes. Las funciones se reemplazan en los tests.
type Searcher struct {
	// RepoSearch devuelve la salida de `pacman -Ss <query>`.
	RepoSearch func(ctx context.Context, query string) (string, error)
	// AURSearch consulta la API de AUR.
	AURSearch func(ctx context.Context, query string) ([]aurResult, error)
	// Installed devuelve los paquetes instalados.
	Installed func(ctx context.Context) (map[string]bool, error)
}

type aurResult struct {
	Name        string  `json:"Name"`
	Version     string  `json:"Version"`
	Description string  `json:"Description"`
	Popularity  float64 `json:"Popularity"`
	NumVotes    int     `json:"NumVotes"`
}

// System es el Searcher real.
func System() Searcher {
	client := &http.Client{Timeout: 8 * time.Second}
	return Searcher{
		RepoSearch: func(ctx context.Context, q string) (string, error) {
			// Cada palabra es un término aparte: pacman busca los que tienen todas.
			args := append([]string{"-Ss", "--"}, strings.Fields(q)...)
			out, err := exec.CommandContext(ctx, "pacman", args...).Output()
			if ee, ok := err.(*exec.ExitError); ok && ee.ExitCode() == 1 {
				return "", nil // sin resultados
			}
			if errors.Is(err, exec.ErrNotFound) {
				return "", nil // fuera de Arch (por ejemplo, desarrollando): solo AUR
			}
			return string(out), err
		},
		AURSearch: func(ctx context.Context, q string) ([]aurResult, error) {
			u := "https://aur.archlinux.org/rpc/v5/search/" + url.PathEscape(q) + "?by=name-desc"
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
			if err != nil {
				return nil, err
			}
			resp, err := client.Do(req)
			if err != nil {
				return nil, err
			}
			defer resp.Body.Close()
			var body struct {
				Type    string      `json:"type"`
				Error   string      `json:"error"`
				Results []aurResult `json:"results"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
				return nil, i18n.Errorf("respuesta de AUR inesperada: %w", err)
			}
			if body.Type == "error" {
				return nil, fmt.Errorf("AUR: %s", body.Error)
			}
			return body.Results, nil
		},
		Installed: func(ctx context.Context) (map[string]bool, error) {
			out, err := exec.CommandContext(ctx, "pacman", "-Qq").Output()
			if errors.Is(err, exec.ErrNotFound) {
				return map[string]bool{}, nil
			}
			if err != nil {
				return nil, err
			}
			set := map[string]bool{}
			for _, n := range strings.Fields(string(out)) {
				set[n] = true
			}
			return set, nil
		},
	}
}

// parsePacman lee la salida de `pacman -Ss`:
//
//	extra/firefox 133.0-1 (grupo) [instalado]
//	    descripción
func parsePacman(out string) []Package {
	var pkgs []Package
	sc := bufio.NewScanner(strings.NewReader(out))
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
			if n := len(pkgs); n > 0 {
				pkgs[n-1].Description = strings.TrimSpace(line)
			}
			continue
		}
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		repo, name, ok := strings.Cut(f[0], "/")
		if !ok {
			continue
		}
		pkgs = append(pkgs, Package{
			Name: name, Version: f[1], Source: "repo", Repo: repo,
			Installed: strings.Contains(line, "[installed") || strings.Contains(line, "[instalado"),
		})
	}
	return pkgs
}

// words normaliza guiones y guiones bajos a espacios: "zen browser" tiene
// que encontrar zen-browser-bin.
func words(s string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return r == ' ' || r == '-' || r == '_'
	}), " ")
}

// relevance ordena: nombre igual, después que empieza igual, después que
// lo contiene, después el resto.
func relevance(name, q string) int {
	q = words(q)
	switch n := words(name); {
	case n == q:
		return 3
	case strings.HasPrefix(n, q):
		return 2
	case strings.Contains(n, q):
		return 1
	}
	return 0
}

// Search busca en los repos y en AUR. Si AUR no responde, devuelve lo de
// los repos y el error de AUR aparte, para mostrarlo sin perder resultados.
func (s Searcher) Search(ctx context.Context, query string, limit int) ([]Package, error) {
	q := strings.ToLower(strings.TrimSpace(query))
	if len([]rune(q)) < MinQuery {
		return nil, nil
	}
	repoOut, err := s.RepoSearch(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("pacman: %w", err)
	}
	repo := parsePacman(repoOut)
	sort.SliceStable(repo, func(i, j int) bool { return relevance(repo[i].Name, q) > relevance(repo[j].Name, q) })

	seen := map[string]bool{}
	for _, p := range repo {
		seen[p.Name] = true
	}
	var aur []Package
	// AUR busca la frase tal cual: con espacios, se prueba también con
	// guiones, que es como suelen llamarse los paquetes.
	var aurRes []aurResult
	var aurErr error
	queries := []string{q}
	if strings.Contains(q, " ") {
		queries = []string{strings.ReplaceAll(words(q), " ", "-"), q}
	}
	got := map[string]bool{}
	failed := 0
	for _, aq := range queries {
		res, err := s.AURSearch(ctx, aq)
		if err != nil {
			failed++
			aurErr = err
			continue
		}
		for _, r := range res {
			if !got[r.Name] {
				got[r.Name] = true
				aurRes = append(aurRes, r)
			}
		}
	}
	if failed < len(queries) {
		aurErr = nil // con que una búsqueda ande alcanza
	}
	sort.SliceStable(aurRes, func(i, j int) bool {
		ri, rj := relevance(aurRes[i].Name, q), relevance(aurRes[j].Name, q)
		if ri != rj {
			return ri > rj
		}
		return aurRes[i].Popularity > aurRes[j].Popularity
	})
	installed := map[string]bool{}
	if len(aurRes) > 0 {
		installed, _ = s.Installed(ctx)
	}
	for _, r := range aurRes {
		if seen[r.Name] {
			continue
		}
		aur = append(aur, Package{
			Name: r.Name, Version: r.Version, Description: r.Description,
			Source: "aur", Repo: "aur", Installed: installed[r.Name],
		})
	}

	// Mezcla: primero lo más relevante; a igual relevancia, los repos
	// oficiales antes que AUR.
	all := append(repo, aur...)
	sort.SliceStable(all, func(i, j int) bool { return relevance(all[i].Name, q) > relevance(all[j].Name, q) })
	for i := range all {
		all[i].X11 = IsX11(all[i].Name)
	}
	if limit > 0 && len(all) > limit {
		all = all[:limit]
	}
	if aurErr != nil {
		return all, i18n.Errorf("AUR no respondió: %w", aurErr)
	}
	return all, nil
}
