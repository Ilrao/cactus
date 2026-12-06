package weather

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

const sample = `{"current_condition":[{"temp_C":"22","FeelsLikeC":"21","weatherCode":"116","weatherDesc":[{"value":"Partly cloudy"}],"lang_es":[{"value":"Parcialmente nublado"}]}],
"nearest_area":[{"areaName":[{"value":"Córdoba"}]}],
"weather":[{"date":"2026-11-30","maxtempC":"24","mintempC":"15","hourly":[{},{},{},{},{"weatherCode":"119"}]},
{"date":"2026-12-01","maxtempC":"26","mintempC":"16","hourly":[{},{},{},{},{"weatherCode":"302"}]}]}`

func TestGetFetchesAndCaches(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if r.URL.Query().Get("format") != "j1" {
			t.Errorf("pedido: %s", r.URL)
		}
		w.Write([]byte(sample))
	}))
	defer srv.Close()
	old := Endpoint
	Endpoint = srv.URL + "/"
	defer func() { Endpoint = old }()

	now := time.Date(2026, 11, 30, 14, 0, 0, 0, time.Local)
	r, err := Get(context.Background(), "", "", now)
	if err != nil {
		t.Fatal(err)
	}
	if r.Temp != 22 || r.Icon != "partly_cloudy_day" || r.Desc != "Parcialmente nublado" || r.Place != "Córdoba" {
		t.Fatalf("%+v", r)
	}
	if len(r.Days) != 2 || r.Days[0].Label != "Hoy" || r.Days[1].Label != "mar" || r.Days[1].Icon != "rainy" || r.Days[0].Max != 24 {
		t.Fatalf("días: %+v", r.Days)
	}
	// Recién pedido: sale de lo guardado.
	if _, err := Get(context.Background(), "", "", now.Add(10*time.Minute)); err != nil || hits != 1 {
		t.Fatalf("hits %d, %v", hits, err)
	}
	// Viejo: se vuelve a pedir.
	Get(context.Background(), "", "", now.Add(time.Hour))
	if hits != 2 {
		t.Fatalf("hits %d", hits)
	}
	// Si el pedido falla, queda lo guardado.
	srv.Close()
	if r, err := Get(context.Background(), "", "", now.Add(3*time.Hour)); err != nil || r.Temp != 22 {
		t.Fatalf("%+v %v", r, err)
	}
	if _, err := os.Stat(CachePath()); err != nil {
		t.Fatal(err)
	}
}

func TestIconNight(t *testing.T) {
	if Icon(113, true) != "clear_night" || Icon(113, false) != "sunny" || Icon(999, false) != "cloud" {
		t.Fatal("íconos")
	}
}

// La descripción va en el idioma pedido: lang_<idioma> o, en inglés,
// weatherDesc. Cambiar de idioma no usa lo guardado en otro.
func TestGetLanguage(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const ja = `{"current_condition":[{"temp_C":"22","weatherCode":"116","weatherDesc":[{"value":"Partly cloudy "}],"lang_ja":[{"value":"晴れ時々曇り"}]}]}`
	var langs []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		langs = append(langs, r.URL.Query().Get("lang"))
		w.Write([]byte(ja))
	}))
	defer srv.Close()
	old := Endpoint
	Endpoint = srv.URL + "/"
	defer func() { Endpoint = old }()

	now := time.Date(2026, 11, 30, 14, 0, 0, 0, time.Local)
	if r, _ := Get(context.Background(), "", "ja", now); r.Desc != "晴れ時々曇り" {
		t.Fatalf("ja: %q", r.Desc)
	}
	if r, _ := Get(context.Background(), "", "en", now); r.Desc != "Partly cloudy" {
		t.Fatalf("en: %q", r.Desc)
	}
	if len(langs) != 2 || langs[0] != "ja" || langs[1] != "en" {
		t.Fatalf("pedidos: %v", langs)
	}
}
