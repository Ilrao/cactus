package setup

import (
	"context"
	"errors"
	"path/filepath"

	"github.com/oarpy/cactus/internal/fans"
	"github.com/oarpy/cactus/internal/i18n"
)

// hardwareStep le da a cactus acceso a CoolerControl, si se eligió. Desde
// la versión 4, CoolerControl pide autenticación hasta para leer: cactus
// crea un token propio con la contraseña de fábrica. Si el usuario ya la
// cambió, le pide que corra `cactus fans connect`.
func hardwareStep(ctx context.Context, e Env) ([]string, error) {
	if !e.has("hardware", "fans") {
		return nil, nil
	}
	tokenPath := filepath.Join(e.ConfigDir, "cactus", "coolercontrol.token")
	cc := e.CoolerControl
	if cc == nil {
		cc = fans.NewCoolerControl(tokenPath)
	}
	if cc.Token() != "" {
		return nil, nil
	}
	if !cc.Running(ctx) {
		return []string{i18n.T("CoolerControl todavía no está corriendo: después de reiniciar, corré cactus fans connect")}, nil
	}
	err := cc.Connect(ctx, fans.DefaultPassword)
	if errors.Is(err, fans.ErrUnauthorized) {
		return []string{i18n.T("Cambiaste la contraseña de CoolerControl: corré cactus fans connect para darle acceso a cactus")}, nil
	}
	if err != nil {
		return nil, err
	}
	return []string{i18n.Tf("Acceso a CoolerControl en %s", e.rel(tokenPath))}, nil
}
