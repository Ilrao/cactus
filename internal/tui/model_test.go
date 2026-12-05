package tui

import (
	"slices"
	"strings"
	"testing"

	"github.com/Ilrao/cactus/internal/catalog"
	"github.com/Ilrao/cactus/internal/distro"
	"github.com/Ilrao/cactus/internal/plan"
	tea "github.com/charmbracelet/bubbletea"
)

func newModel() Model {
	d := distro.Info{ID: "cachyos", Name: "CachyOS", Family: distro.FamilyArch, Supported: true}
	return New(d, plan.Defaults(), func(s plan.Selection) plan.Plan { return plan.Build(s, d, nil) })
}

func press(m Model, keys ...string) Model {
	for _, k := range keys {
		var msg tea.KeyMsg
		switch k {
		case "enter":
			msg = tea.KeyMsg{Type: tea.KeyEnter}
		case "esc":
			msg = tea.KeyMsg{Type: tea.KeyEsc}
		case "up":
			msg = tea.KeyMsg{Type: tea.KeyUp}
		case "down":
			msg = tea.KeyMsg{Type: tea.KeyDown}
		case " ":
			msg = tea.KeyMsg{Type: tea.KeySpace, Runes: []rune(" ")}
		default:
			msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		}
		next, _ := m.Update(msg)
		m = next.(Model)
	}
	return m
}

func indexOf(id string) int {
	for i, c := range catalog.Categories {
		if c.ID == id {
			return i
		}
	}
	panic(id)
}

func moveTo(m Model, id string) Model {
	for m.cursor != indexOf(id) {
		m = press(m, "down")
	}
	return m
}

func TestSingleSelect(t *testing.T) {
	m := moveTo(newModel(), "shell")
	m = press(m, "enter") // abre el selector en zsh
	m = press(m, "down")  // fish
	m = press(m, "enter")
	if got := m.sel["shell"]; !slices.Equal(got, []string{"fish"}) {
		t.Fatalf("shell = %v", got)
	}
	if m.screen != screenMenu {
		t.Fatal("debería volver al menú")
	}
}

func TestMultiSelectAndEscDiscards(t *testing.T) {
	m := moveTo(newModel(), "ide")
	// Al abrir, el cursor está sobre Neovim (la opción marcada); se sube a VS Code.
	m = press(m, "enter", "up", "up", " ", "esc") // marca VS Code y descarta
	if got := m.sel["ide"]; !slices.Equal(got, []string{"neovim"}) {
		t.Fatalf("esc no descartó: %v", got)
	}
	m = press(m, "enter", "up", "up", " ", "enter") // marca VS Code y confirma
	if got := m.sel["ide"]; !slices.Equal(got, []string{"code", "neovim"}) {
		t.Fatalf("ide = %v", got)
	}
}

func TestSelectionIsNotShared(t *testing.T) {
	m0 := moveTo(newModel(), "shell")
	m1 := press(m0, "enter", "down", "enter")
	if m0.sel["shell"][0] != "zsh" || m1.sel["shell"][0] != "fish" {
		t.Fatal("cambiar un modelo modificó otro")
	}
}

func TestInstallFlow(t *testing.T) {
	m := press(newModel(), "i")
	if m.screen != screenConfirm {
		t.Fatal("i debería abrir el resumen")
	}
	if !strings.Contains(m.View(), "pkexec") {
		t.Fatal("el resumen tiene que avisar que se usa pkexec")
	}
	m = press(m, "esc")
	if m.screen != screenMenu || m.Result().Confirmed {
		t.Fatal("esc debería volver sin confirmar")
	}
	m = press(m, "i", "enter")
	if !m.Result().Confirmed {
		t.Fatal("enter debería confirmar")
	}
}

func TestThemeFollowsStyle(t *testing.T) {
	m := moveTo(newModel(), "style")
	if m.theme().marker != m3Theme.marker {
		t.Fatal("por defecto debería usar el tema M3")
	}
	m = press(m, "enter", "down", "enter")
	if m.theme().marker != pixelTheme.marker {
		t.Fatal("al elegir Pixel Art la TUI debería cambiar de tema")
	}
}

func TestCursorWraps(t *testing.T) {
	m := press(newModel(), "up")
	if m.cursor != m.installRow() {
		t.Fatalf("cursor = %d", m.cursor)
	}
	m = press(m, "down")
	if m.cursor != 0 {
		t.Fatalf("cursor = %d", m.cursor)
	}
}

func TestLogoShape(t *testing.T) {
	if len(logoPixels)%2 != 0 {
		t.Fatal("el logo necesita una cantidad par de filas")
	}
	for i, row := range logoPixels {
		if len(row) != len(logoPixels[0]) {
			t.Fatalf("la fila %d tiene otro ancho", i)
		}
		for _, r := range row {
			if _, ok := m3Theme.logoColors[r]; r != '.' && !ok {
				t.Fatalf("color sin definir: %q", r)
			}
			if _, ok := pixelTheme.logoColors[r]; r != '.' && !ok {
				t.Fatalf("color sin definir en Pixel Art: %q", r)
			}
		}
	}
}
