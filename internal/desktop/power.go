package desktop

import (
	"context"

	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/theme"
)

// powerAction es una opción del menú de energía.
type powerAction struct {
	Label string   // en español; se muestra con i18n.T
	Cmd   []string // "" en Cmd[0] significa bloquear con cactus
}

// powerActions no necesitan root: logind deja suspender, reiniciar y
// apagar al usuario de la sesión activa.
var powerActions = []powerAction{
	{i18n.M("Bloquear"), nil},
	{i18n.M("Suspender"), []string{"systemctl", "suspend"}},
	{i18n.M("Cerrar sesión"), []string{"niri", "msg", "action", "quit", "--skip-confirmation"}},
	{i18n.M("Reiniciar"), []string{"systemctl", "reboot"}},
	{i18n.M("Apagar"), []string{"systemctl", "poweroff"}},
}

func powerByLabel(label string) (powerAction, bool) {
	for _, a := range powerActions {
		if i18n.T(a.Label) == label {
			return a, true
		}
	}
	return powerAction{}, false
}

// PowerMenu muestra el menú de energía de cactushell. Si la shell no
// corre, usa uno de texto (fuzzel) y ejecuta lo elegido.
func PowerMenu(ctx context.Context, palette theme.Palette) error {
	if _, err := ShellIPC(ctx, "power", "toggle"); err == nil {
		return nil
	}
	labels := make([]string, len(powerActions))
	for i, a := range powerActions {
		labels[i] = i18n.T(a.Label)
	}
	choice, err := dmenu(ctx, i18n.T("Energía: "), labels)
	if err != nil || choice == "" {
		return err
	}
	a, ok := powerByLabel(choice)
	if !ok {
		return i18n.Errorf("opción desconocida: %q", choice)
	}
	if a.Cmd == nil {
		return Lock(ctx, palette)
	}
	if a.Label == "Suspender" {
		return Suspend(ctx)
	}
	return run(ctx, a.Cmd[0], a.Cmd[1:]...)
}

// Suspend bloquea la pantalla y suspende. cactushell espera a que el
// compositor confirme el bloqueo, así al volver no se ve el escritorio ni
// por un instante. Sin la shell, suspende directo.
func Suspend(ctx context.Context) error {
	if _, err := ShellIPC(ctx, "lock", "suspend"); err == nil {
		return nil
	}
	return run(ctx, "systemctl", "suspend")
}
