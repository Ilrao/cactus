package tui

import (
	"slices"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/oarpy/cactus/internal/distro"
	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/plan"
	"github.com/oarpy/cactus/internal/system"
)

func newModel() Model {
	d := distro.Info{ID: "cachyos", Name: "CachyOS", Family: distro.FamilyArch, Supported: true}
	return New(d, plan.Defaults(), func(s plan.Selection) plan.Plan { return plan.Build(s, d, nil) }, Options{})
}

func freshModel() Model {
	d := distro.Info{ID: "arch", Name: "Arch Linux", Family: distro.FamilyArch, Supported: true}
	disks := []system.Disk{{Path: "/dev/nvme0n1", Model: "Samsung SSD 980", SizeBytes: 500e9, SectorSize: 512}}
	zones := []string{"UTC", "America/Argentina/Buenos_Aires", "America/Mexico_City", "Europe/Madrid"}
	return New(d, plan.Defaults(), func(s plan.Selection) plan.Plan { return plan.Build(s, d, nil) },
		Options{Fresh: true, Disks: disks, Timezones: zones})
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
		case "backspace":
			msg = tea.KeyMsg{Type: tea.KeyBackspace}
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

// typeText escribe texto en un campo, letra por letra.
func typeText(m Model, s string) Model {
	for _, r := range s {
		next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = next.(Model)
	}
	return m
}

// moveTo lleva el cursor a la fila de una categoría o de un campo de texto.
func moveTo(m Model, id string) Model {
	for range len(m.items) {
		it := m.item()
		if (it.kind == itemCategory && m.cats[it.cat].ID == id) || (it.kind == itemText && it.field == id) {
			return m
		}
		m = press(m, "down")
	}
	panic("no está en el menú: " + id)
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
	if m.cursor != m.installIndex() {
		t.Fatalf("cursor = %d", m.cursor)
	}
	m = press(m, "down")
	if m.cursor != 0 {
		t.Fatalf("cursor = %d", m.cursor)
	}
}

func TestFreshSkipsHeaders(t *testing.T) {
	m := freshModel()
	if m.item().kind == itemHeader {
		t.Fatal("el cursor no puede arrancar en un encabezado")
	}
	for range len(m.items) * 2 {
		m = press(m, "down")
		if m.item().kind == itemHeader {
			t.Fatal("el cursor no puede caer en un encabezado")
		}
	}
}

func TestFreshNeedsDiskUserAndPassword(t *testing.T) {
	m := press(freshModel(), "i")
	if got := m.missing(); len(got) != 3 {
		t.Fatalf("falta = %v", got)
	}
	m = press(m, "enter")
	if m.screen != screenMenu || m.Result().Confirmed {
		t.Fatal("sin datos no se puede confirmar")
	}
}

func TestPasswordFlow(t *testing.T) {
	m := moveTo(freshModel(), fieldPassword)
	m = press(m, "enter")
	m = typeText(m, "12")
	m = press(m, "enter")
	if m.inputErr == "" || m.screen != screenText {
		t.Fatal("una contraseña de menos de 3 caracteres tiene que dar error")
	}
	m = press(m, "backspace", "backspace")
	m = typeText(m, "secreta1")
	m = press(m, "enter")
	m = typeText(m, "otra-cosa")
	m = press(m, "enter")
	if m.inputErr == "" || m.password != "" {
		t.Fatal("si no coinciden no se guarda")
	}
	m = typeText(m, "secreta1")
	m = press(m, "enter")
	m = typeText(m, "secreta1")
	m = press(m, "enter")
	if m.password != "secreta1" || m.screen != screenMenu {
		t.Fatalf("password=%q screen=%v err=%q", m.password, m.screen, m.inputErr)
	}
	if strings.Contains(m.View(), "secreta1") {
		t.Fatal("la contraseña no puede verse en pantalla")
	}
}

func TestUsernameValidation(t *testing.T) {
	m := moveTo(freshModel(), fieldUsername)
	m = press(m, "enter")
	m = typeText(m, "Ana Pérez")
	m = press(m, "enter")
	if m.inputErr == "" {
		t.Fatal("un usuario inválido tiene que dar error")
	}
}

func TestLanguageSuggestsKeyboardAndTimezone(t *testing.T) {
	m := moveTo(freshModel(), "language")
	m = press(m, "enter")
	for m.visibleOptions()[m.pcursor].ID != "es_ES" {
		m = press(m, "down")
	}
	m = press(m, "enter")
	if m.sel["keyboard"][0] != "es" || m.sel["timezone"][0] != "Europe/Madrid" {
		t.Fatalf("teclado=%v zona=%v", m.sel["keyboard"], m.sel["timezone"])
	}

	// Si el teclado se eligió a mano, cambiar el idioma no lo pisa.
	m = moveTo(m, "keyboard")
	m = press(m, "enter")
	for m.visibleOptions()[m.pcursor].ID != "us" {
		m = press(m, "down")
	}
	m = press(m, "enter")
	m = moveTo(m, "language")
	m = press(m, "enter")
	for m.visibleOptions()[m.pcursor].ID != "es_MX" {
		m = press(m, "down")
	}
	m = press(m, "enter")
	if m.sel["keyboard"][0] != "us" || m.sel["timezone"][0] != "America/Mexico_City" {
		t.Fatalf("teclado=%v zona=%v", m.sel["keyboard"], m.sel["timezone"])
	}
}

func TestLanguageChangesUILanguage(t *testing.T) {
	defer i18n.Set("es")
	m := moveTo(freshModel(), "language")
	m = press(m, "enter")
	for m.visibleOptions()[m.pcursor].ID != "ja_JP" {
		m = press(m, "down")
	}
	m = press(m, "enter")
	if got := i18n.Lang(); got != "ja" {
		t.Fatalf("idioma de la interfaz = %q, quería ja", got)
	}
	if m.sel["keyboard"][0] != "jp" || m.sel["timezone"][0] != "Asia/Tokyo" {
		t.Fatalf("teclado=%v zona=%v", m.sel["keyboard"], m.sel["timezone"])
	}
}

func TestFreshDefaultLanguageFollowsUI(t *testing.T) {
	defer i18n.Set("es")
	i18n.Set("en")
	m := freshModel()
	if m.sel["language"][0] != "en_US" || m.sel["keyboard"][0] != "us" || m.sel["timezone"][0] != "America/New_York" {
		t.Fatalf("idioma=%v teclado=%v zona=%v", m.sel["language"], m.sel["keyboard"], m.sel["timezone"])
	}
}

func TestTimezoneFilter(t *testing.T) {
	m := moveTo(freshModel(), "timezone")
	m = press(m, "enter")
	m = typeText(m, "madr")
	opts := m.visibleOptions()
	if len(opts) != 1 || opts[0].ID != "Europe/Madrid" {
		t.Fatalf("filtrado: %v", opts)
	}
	m = press(m, "enter")
	if m.sel["timezone"][0] != "Europe/Madrid" {
		t.Fatalf("zona = %v", m.sel["timezone"])
	}
}

func TestFreshConfirmNeedsWord(t *testing.T) {
	m := moveTo(freshModel(), "disk")
	m = press(m, "enter", "enter")
	m = moveTo(m, fieldUsername)
	m = press(m, "enter")
	m = typeText(m, "ana")
	m = press(m, "enter")
	m = moveTo(m, fieldPassword)
	m = press(m, "enter")
	m = typeText(m, "secreta1")
	m = press(m, "enter")
	m = typeText(m, "secreta1")
	m = press(m, "enter")
	if len(m.missing()) != 0 {
		t.Fatalf("falta = %v", m.missing())
	}
	m = press(m, "i")
	if !strings.Contains(m.View(), "/dev/nvme0n1") {
		t.Fatal("la confirmación tiene que nombrar el disco que se borra")
	}
	m = press(m, "enter")
	if m.Result().Confirmed {
		t.Fatal("sin escribir la palabra no se confirma")
	}
	m = typeText(m, "erase")
	m = press(m, "enter")
	res := m.Result()
	if !res.Confirmed || res.Password != "secreta1" || res.Selection["username"][0] != "ana" {
		t.Fatalf("resultado: %+v", res)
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

func TestRenderFill(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	count := func(s string, c lipgloss.Color) int {
		return strings.Count(s, lipgloss.NewStyle().Foreground(c).Render("██"))
	}
	empty0 := count(renderFill(m3Theme, 0), m3Theme.logoEmpty)
	empty50 := count(renderFill(m3Theme, 50), m3Theme.logoEmpty)
	empty100 := count(renderFill(m3Theme, 100), m3Theme.logoEmpty)
	if !(empty0 > empty50 && empty50 > empty100 && empty100 == 0) {
		t.Fatalf("el cactus se tiene que ir llenando: %d, %d, %d", empty0, empty50, empty100)
	}
	if count(renderFill(m3Theme, 0), m3Theme.logoColors['S']) == 0 {
		t.Fatal("el suelo tiene color desde el principio")
	}
}
