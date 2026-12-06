package setup

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oarpy/cactus/internal/fans"
	"github.com/oarpy/cactus/internal/plan"
)

func TestHardwareStep(t *testing.T) {
	password := fans.DefaultPassword
	mux := http.NewServeMux()
	mux.HandleFunc("GET /handshake", func(w http.ResponseWriter, r *http.Request) {})
	mux.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {
		if _, p, _ := r.BasicAuth(); p != password {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "cc", Value: "s"})
	})
	mux.HandleFunc("POST /tokens", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"token":"cc_1"}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	e, _ := testEnv(t, plan.Selection{"hardware": {"fans"}})
	tokenPath := filepath.Join(e.ConfigDir, "cactus", "coolercontrol.token")
	e.CoolerControl = fans.NewCoolerControl(tokenPath)
	e.CoolerControl.URL = srv.URL

	// Contraseña cambiada: no falla, avisa qué hacer.
	password = "otra"
	acts, err := hardwareStep(context.Background(), e)
	if err != nil || len(acts) != 1 || !strings.Contains(acts[0], "cactus fans connect") {
		t.Fatalf("%v %v", acts, err)
	}

	password = fans.DefaultPassword
	if _, err := hardwareStep(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(tokenPath); strings.TrimSpace(string(b)) != "cc_1" {
		t.Fatalf("token: %q", b)
	}
	// Con token, no hace nada más.
	if acts, _ := hardwareStep(context.Background(), e); len(acts) != 0 {
		t.Fatalf("%v", acts)
	}

	none, _ := testEnv(t, plan.Selection{})
	if acts, err := hardwareStep(context.Background(), none); acts != nil || err != nil {
		t.Fatal("sin elegir coolers no hace nada")
	}
}

func TestRootScriptHardware(t *testing.T) {
	script, _ := RootScript(plan.Selection{"hardware": {"fans", "rgb"}}, "")
	for _, want := range []string{"bluetooth.service", "power-profiles-daemon.service", "tlp.service", "coolercontrold.service", "openrgb.service", "modprobe i2c-dev"} {
		if !strings.Contains(script, want) {
			t.Errorf("falta %q", want)
		}
	}
	script, _ = RootScript(plan.Selection{}, "")
	if strings.Contains(script, "coolercontrold") || strings.Contains(script, "openrgb") {
		t.Error("CoolerControl y OpenRGB solo si se eligieron")
	}
}

func TestShellScript(t *testing.T) {
	got := ShellScript(plan.Selection{"shell": {"zsh"}}, "ana")
	if got != `if sh=$(command -v zsh); then usermod --shell "$sh" 'ana'; fi` {
		t.Fatal(got)
	}
	if ShellScript(plan.Selection{"shell": {"bash"}}, "ana") != "" || ShellScript(plan.Selection{}, "ana") != "" {
		t.Fatal("con bash no hay que cambiar nada")
	}
}

func TestFacecamStep(t *testing.T) {
	e, _ := testEnv(t, plan.Selection{"hardware": {"facecam"}})
	var calls []string
	e.SystemctlUser = func(_ context.Context, args ...string) error {
		calls = append(calls, strings.Join(args, " "))
		return nil
	}
	acts, err := facecamStep(context.Background(), e)
	if err != nil || len(acts) != 1 || !strings.Contains(acts[0], "Facecam Virtual") {
		t.Fatalf("%v %v", acts, err)
	}
	if strings.Join(calls, "; ") != "daemon-reload; enable --now "+FacecamUnit {
		t.Fatalf("systemctl --user: %v", calls)
	}

	none, _ := testEnv(t, plan.Selection{"hardware": {"fans"}})
	none.SystemctlUser = func(context.Context, ...string) error { t.Fatal("sin la Facecam no toca systemd"); return nil }
	if acts, err := facecamStep(context.Background(), none); acts != nil || err != nil {
		t.Fatal("sin elegir la Facecam no hace nada")
	}

	root, _ := RootScript(plan.Selection{"hardware": {"facecam"}}, "")
	if !strings.Contains(root, "modprobe v4l2loopback") {
		t.Fatalf("el script de root carga v4l2loopback:\n%s", root)
	}
}
