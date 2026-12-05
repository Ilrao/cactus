package fans

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeSensor(t *testing.T, dir, name, value string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(value+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestReadHwmon(t *testing.T) {
	root := t.TempDir()
	cpu := filepath.Join(root, "hwmon2")
	writeSensor(t, cpu, "name", "k10temp")
	writeSensor(t, cpu, "temp1_input", "54250")
	writeSensor(t, cpu, "temp1_label", "Tctl")
	board := filepath.Join(root, "hwmon4")
	writeSensor(t, board, "name", "nct6798")
	writeSensor(t, board, "fan2_input", "1240")
	writeSensor(t, board, "pwm2", "107")
	writeSensor(t, board, "fan10_input", "0")
	writeSensor(t, board, "temp1_input", "0") // sensor sin conectar

	temps, fans := readHwmon(root)
	if len(temps) != 1 || temps[0].Device != "CPU" || temps[0].Label != "Tctl" || temps[0].Kind != KindCPU || temps[0].C != 54.25 {
		t.Fatalf("temps: %+v", temps)
	}
	if len(fans) != 2 || fans[0].Label != "Ventilador 2" || fans[0].RPM != 1240 || int(fans[0].Duty) != 41 || fans[1].Duty != -1 {
		t.Fatalf("fans: %+v", fans)
	}
}

// fakeDaemon imita las rutas de coolercontrold que usa cactus.
func fakeDaemon(t *testing.T, token string) (*httptest.Server, *[]string) {
	var calls []string
	mux := http.NewServeMux()
	authed := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer "+token {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			h(w, r)
		}
	}
	reply := func(body string) http.HandlerFunc {
		return authed(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(body)) })
	}
	mux.HandleFunc("GET /handshake", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"shake":true}`))
	})
	mux.HandleFunc("GET /devices", reply(`{"devices":[
		{"uid":"cpu1","name":"AMD Ryzen 7 7800X3D","type":"CPU","info":{"temps":{"temp1":{"label":"Tctl"}},"channels":{}}},
		{"uid":"aio","name":"Kraken","type":"Liquidctl","info":{"temps":{"liquid":{"label":"Liquid"}},
			"channels":{"fan":{"label":null,"speed_options":{"fixed_enabled":true}},"pump":{"label":"Bomba","speed_options":{"fixed_enabled":true}},"ring":{"label":"Anillo","speed_options":null}}}}]}`))
	mux.HandleFunc("GET /status", reply(`{"devices":[
		{"uid":"cpu1","status_history":[{"temps":[{"name":"temp1","temp":54.2}],"channels":[]}]},
		{"uid":"aio","status_history":[{"temps":[{"name":"liquid","temp":33.1}],"channels":[{"name":"fan","rpm":980,"duty":40},{"name":"pump","rpm":2800},{"name":"ring"}]}]}]}`))
	mux.HandleFunc("GET /modes", reply(`{"modes":[{"uid":"m1","name":"Silencioso"},{"uid":"m2","name":"Rendimiento"}]}`))
	mux.HandleFunc("GET /modes-active", reply(`{"current_mode_uid":"m1","previous_mode_uid":null}`))
	mux.HandleFunc("POST /modes-active/{uid}", authed(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, "activate "+r.PathValue("uid"))
	}))
	mux.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {
		user, pass, _ := r.BasicAuth()
		if user != "CCAdmin" || pass != "secreta" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "cc", Value: "sesion"})
	})
	mux.HandleFunc("POST /tokens", func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie("cc"); err != nil || c.Value != "sesion" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		var req map[string]any
		json.NewDecoder(r.Body).Decode(&req)
		calls = append(calls, "token "+req["label"].(string))
		w.Write([]byte(`{"id":"1","label":"cactus","token":"` + token + `","write_access":true}`))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, &calls
}

func TestCoolerControlFlow(t *testing.T) {
	srv, calls := fakeDaemon(t, "cc_abc")
	tokenPath := filepath.Join(t.TempDir(), "cactus", "coolercontrol.token")
	cc := NewCoolerControl(tokenPath)
	cc.URL = srv.URL
	r := Reader{CC: cc, HwmonRoot: t.TempDir()}
	ctx := context.Background()

	// Sin token: avisa que hace falta conectar y muestra hwmon.
	st := r.Read(ctx)
	if !st.Daemon || !st.NeedsToken || st.Source != "hwmon" {
		t.Fatalf("sin token: %+v", st)
	}

	if err := cc.Connect(ctx, "mala"); err != ErrUnauthorized {
		t.Fatalf("contraseña mala: %v", err)
	}
	if err := cc.Connect(ctx, "secreta"); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(tokenPath); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("token guardado: %v %v", info, err)
	}

	st = r.Read(ctx)
	if st.Source != "coolercontrol" || st.ActiveMode != "m1" || len(st.Modes) != 2 {
		t.Fatalf("estado: %+v", st)
	}
	if len(st.Temps) != 2 || st.Temps[0].Kind != KindCPU || st.Temps[1].Kind != KindLiquid || st.Temps[1].C != 33.1 {
		t.Fatalf("temps: %+v", st.Temps)
	}
	if len(st.Fans) != 2 || st.Fans[0].Label != "fan" || st.Fans[0].Duty != 40 || st.Fans[1].Label != "Bomba" || st.Fans[1].Duty != -1 {
		t.Fatalf("ventiladores (sin el anillo de luz): %+v", st.Fans)
	}

	if m, err := cc.SetMode(ctx, "rendimiento"); err != nil || m.UID != "m2" {
		t.Fatalf("modo: %+v %v", m, err)
	}
	if _, err := cc.SetMode(ctx, "turbo"); err == nil {
		t.Fatal("un modo que no existe tiene que fallar")
	}
	if strings.Join(*calls, ",") != "token cactus,activate m2" {
		t.Fatalf("llamadas: %v", *calls)
	}
}

func TestReadWithoutDaemon(t *testing.T) {
	cc := NewCoolerControl(filepath.Join(t.TempDir(), "token"))
	cc.URL = "http://127.0.0.1:1"
	st := Reader{CC: cc, HwmonRoot: t.TempDir()}.Read(context.Background())
	if st.Daemon || st.NeedsToken || st.Source != "hwmon" || st.Temps == nil || st.Modes == nil {
		t.Fatalf("%+v", st)
	}
}
