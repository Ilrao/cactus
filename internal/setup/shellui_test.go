package setup

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Corre las pruebas de la interfaz de cactushell (shell/preview/test.sh:
// QtTest con el mouse simulado). Se saltea si no están qmltestrunner y el
// módulo QML QtTest de Qt 6.
func TestShellUI(t *testing.T) {
	runner := "/usr/lib/qt6/bin/qmltestrunner"
	if p, err := exec.LookPath("qmltestrunner"); err == nil {
		runner = p
	}
	if _, err := os.Stat(runner); err != nil {
		t.Skip("qmltestrunner de Qt 6 no está instalado")
	}
	script, _ := filepath.Abs(filepath.Join("..", "..", "shell", "preview", "test.sh"))
	out, err := exec.Command(script).CombinedOutput()
	if strings.Contains(string(out), `module "QtTest" is not installed`) {
		t.Skip("falta el módulo QML QtTest")
	}
	if err != nil || !strings.Contains(string(out), "0 failed") {
		t.Fatalf("%v\n%s", err, out)
	}
}
