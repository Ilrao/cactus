package pkgsearch

import (
	"context"
	"errors"
	"strings"
	"testing"
)

const pacmanOut = `extra/firefox-developer-edition 134.0b5-1
    Navegador para desarrolladores
extra/firefox 133.0-1 [installed]
    Fast, Private & Safe Web Browser
extra/firefox-i18n-es-ar 133.0-1 (firefox-i18n)
    Spanish (Argentina) language pack for Firefox
`

func fake(aur []aurResult, aurErr error) Searcher {
	return Searcher{
		RepoSearch: func(_ context.Context, q string) (string, error) {
			if q == "firefox" {
				return pacmanOut, nil
			}
			return "", nil
		},
		AURSearch: func(context.Context, string) ([]aurResult, error) { return aur, aurErr },
		Installed: func(context.Context) (map[string]bool, error) {
			return map[string]bool{"firefox-nightly-bin": true}, nil
		},
	}
}

func names(ps []Package) string {
	var n []string
	for _, p := range ps {
		n = append(n, p.Source+":"+p.Name)
	}
	return strings.Join(n, " ")
}

func TestParsePacman(t *testing.T) {
	ps := parsePacman(pacmanOut)
	if len(ps) != 3 || ps[1].Name != "firefox" || !ps[1].Installed || ps[1].Repo != "extra" || ps[1].Description != "Fast, Private & Safe Web Browser" {
		t.Fatalf("%+v", ps)
	}
	if ps[0].Installed || ps[2].Version != "133.0-1" {
		t.Fatalf("%+v", ps)
	}
}

func TestSearchMergesAndRanks(t *testing.T) {
	s := fake([]aurResult{
		{Name: "firefox-nightly-bin", Version: "135", Popularity: 2},
		{Name: "librewolf-firefox-theme", Version: "1", Popularity: 9},
		{Name: "firefox-esr-bin", Version: "128", Popularity: 5},
		{Name: "firefox", Version: "dup"}, // ya está en los repos
	}, nil)
	got, err := s.Search(context.Background(), "Firefox", 0)
	if err != nil {
		t.Fatal(err)
	}
	want := "repo:firefox repo:firefox-developer-edition repo:firefox-i18n-es-ar aur:firefox-esr-bin aur:firefox-nightly-bin aur:librewolf-firefox-theme"
	if names(got) != want {
		t.Fatalf("orden:\n%s\nesperado:\n%s", names(got), want)
	}
	for _, p := range got {
		if p.Name == "firefox-nightly-bin" && !p.Installed {
			t.Error("tiene que marcar los de AUR instalados")
		}
	}
}

func TestSearchShortQuery(t *testing.T) {
	got, err := fake(nil, nil).Search(context.Background(), "f", 0)
	if err != nil || got != nil {
		t.Fatalf("una letra no busca: %v %v", got, err)
	}
}

func TestSearchAURDown(t *testing.T) {
	got, err := fake(nil, errors.New("sin red")).Search(context.Background(), "firefox", 0)
	if err == nil || !strings.Contains(err.Error(), "AUR") {
		t.Fatalf("tiene que avisar que AUR no respondió: %v", err)
	}
	if len(got) != 3 {
		t.Fatal("sin AUR igual devuelve lo de los repos")
	}
}

func TestX11(t *testing.T) {
	for _, n := range []string{"xorg-xwayland", "xf86-video-intel", "xterm", "xclip"} {
		if !IsX11(n) {
			t.Errorf("%s es de X11", n)
		}
	}
	for _, n := range []string{"wl-clipboard", "foot", "xdg-utils", "xz", "firefox", "i3status-rust"} {
		if IsX11(n) {
			t.Errorf("%s no es de X11", n)
		}
	}
	if err := Install(context.Background(), "xterm", false); err == nil || !strings.Contains(err.Error(), "Wayland") {
		t.Fatalf("no tiene que instalar X11: %v", err)
	}
}

func TestLimit(t *testing.T) {
	got, _ := fake([]aurResult{{Name: "firefox-a"}, {Name: "firefox-b"}}, nil).Search(context.Background(), "firefox", 4)
	if len(got) != 4 {
		t.Fatalf("límite: %d", len(got))
	}
}

func TestSearchWithSpaces(t *testing.T) {
	var asked []string
	s := fake(nil, nil)
	s.AURSearch = func(_ context.Context, q string) ([]aurResult, error) {
		asked = append(asked, q)
		if q == "zen-browser" {
			return []aurResult{{Name: "zen-browser-bin", Popularity: 30}, {Name: "zen-browser-i18n-es-ar", Popularity: 1}}, nil
		}
		return []aurResult{{Name: "zen-browser-i18n-es-ar", Popularity: 1}, {Name: "some-theme", Popularity: 50}}, nil
	}
	got, err := s.Search(context.Background(), "Zen Browser", 0)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(asked, ",") != "zen-browser,zen browser" {
		t.Fatalf("búsquedas en AUR: %v", asked)
	}
	if names(got) != "aur:zen-browser-bin aur:zen-browser-i18n-es-ar aur:some-theme" {
		t.Fatalf("orden: %s", names(got))
	}
}
