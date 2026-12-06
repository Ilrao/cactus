// Package weather trae el clima para la barra (el módulo Clima y el
// pronóstico del calendario) desde wttr.in, sin clave. La ubicación sale de
// la IP, salvo que se elija una. Se guarda en ~/.cache/cactus/weather.json
// y se vuelve a pedir pasada media hora.
package weather

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/oarpy/cactus/internal/i18n"
)

// Report es lo que muestra la shell.
type Report struct {
	Temp    int       `json:"temp"`
	Feels   int       `json:"feels"`
	Icon    string    `json:"icon"` // nombre de Material Symbols
	Desc    string    `json:"desc"`
	Place   string    `json:"place"`
	Days    []Day     `json:"days"`
	Fetched time.Time `json:"fetched"`
}

// Day es un día del pronóstico.
type Day struct {
	Label string `json:"label"` // "Hoy", "dom", "lun"…
	Max   int    `json:"max"`
	Min   int    `json:"min"`
	Icon  string `json:"icon"`
}

// MaxAge es cuánto dura lo guardado.
const MaxAge = 30 * time.Minute

// Endpoint es la dirección de wttr.in (se cambia en las pruebas).
var Endpoint = "https://wttr.in/"

// CachePath es donde se guarda el último pedido.
func CachePath() string {
	dir := os.Getenv("XDG_CACHE_HOME")
	if dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".cache")
	}
	return filepath.Join(dir, "cactus", "weather.json")
}

// Get devuelve el clima guardado si es reciente (y de la misma ubicación e
// idioma); si no, lo pide. Si el pedido falla pero hay algo guardado,
// devuelve eso. lang es el idioma de la descripción ("es", "en", "pt",
// "ja"; vacío = español).
func Get(ctx context.Context, location, lang string, now time.Time) (Report, error) {
	if lang == "" {
		lang = "es"
	}
	cache := CachePath()
	var saved struct {
		Location string `json:"location"`
		Lang     string `json:"lang"`
		Report
	}
	if b, err := os.ReadFile(cache); err == nil && json.Unmarshal(b, &saved) == nil && saved.Location == location && (saved.Lang == lang || saved.Lang == "" && lang == "es") {
		if now.Sub(saved.Fetched) < MaxAge {
			return saved.Report, nil
		}
	} else {
		saved.Fetched = time.Time{}
	}
	r, err := Fetch(ctx, location, lang, now)
	if err != nil {
		if !saved.Fetched.IsZero() {
			return saved.Report, nil
		}
		return Report{}, err
	}
	saved.Location, saved.Lang, saved.Report = location, lang, r
	if b, err := json.Marshal(saved); err == nil {
		os.MkdirAll(filepath.Dir(cache), 0o755)
		os.WriteFile(cache, b, 0o644)
	}
	return r, nil
}

// Fetch pide el clima a wttr.in, con la descripción en lang.
func Fetch(ctx context.Context, location, lang string, now time.Time) (Report, error) {
	if lang == "" {
		lang = "es"
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", Endpoint+url.PathEscape(location)+"?format=j1&lang="+url.QueryEscape(lang), nil)
	if err != nil {
		return Report{}, err
	}
	req.Header.Set("User-Agent", "cactus")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return Report{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Report{}, i18n.Errorf("wttr.in respondió %s", resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return Report{}, err
	}
	var raw wttr
	if err := json.Unmarshal(body, &raw); err != nil {
		return Report{}, i18n.Errorf("respuesta de wttr.in: %w", err)
	}
	r := raw.report(now)
	// La descripción traducida viene en lang_<idioma> (en inglés no hay:
	// queda weatherDesc).
	var loc struct {
		Current []map[string]json.RawMessage `json:"current_condition"`
	}
	if lang != "es" && json.Unmarshal(body, &loc) == nil && len(loc.Current) > 0 {
		var v []struct{ Value string }
		if json.Unmarshal(loc.Current[0]["lang_"+lang], &v) == nil && len(v) > 0 {
			r.Desc = v[0].Value
		} else if lang == "en" {
			var d []struct{ Value string }
			if json.Unmarshal(loc.Current[0]["weatherDesc"], &d) == nil && len(d) > 0 {
				r.Desc = strings.TrimSpace(d[0].Value)
			}
		}
	}
	return r, nil
}

type wttr struct {
	Current []struct {
		TempC  string                   `json:"temp_C"`
		Feels  string                   `json:"FeelsLikeC"`
		Code   string                   `json:"weatherCode"`
		Desc   []struct{ Value string } `json:"weatherDesc"`
		LangEs []struct{ Value string } `json:"lang_es"`
	} `json:"current_condition"`
	Area []struct {
		AreaName []struct{ Value string } `json:"areaName"`
	} `json:"nearest_area"`
	Weather []struct {
		Date   string `json:"date"`
		MaxC   string `json:"maxtempC"`
		MinC   string `json:"mintempC"`
		Hourly []struct {
			Code string `json:"weatherCode"`
		} `json:"hourly"`
	} `json:"weather"`
}

func (w wttr) report(now time.Time) Report {
	r := Report{Fetched: now, Icon: "cloud"}
	if len(w.Current) > 0 {
		c := w.Current[0]
		r.Temp, _ = strconv.Atoi(c.TempC)
		r.Feels, _ = strconv.Atoi(c.Feels)
		code, _ := strconv.Atoi(c.Code)
		night := now.Hour() < 7 || now.Hour() >= 20
		r.Icon = Icon(code, night)
		switch {
		case len(c.LangEs) > 0:
			r.Desc = c.LangEs[0].Value
		case len(c.Desc) > 0:
			r.Desc = c.Desc[0].Value
		}
	}
	if len(w.Area) > 0 && len(w.Area[0].AreaName) > 0 {
		r.Place = w.Area[0].AreaName[0].Value
	}
	today := now.Format("2006-01-02")
	for _, d := range w.Weather {
		day := Day{}
		day.Max, _ = strconv.Atoi(d.MaxC)
		day.Min, _ = strconv.Atoi(d.MinC)
		// El de la tarde (las 12) representa al día.
		if len(d.Hourly) > 4 {
			code, _ := strconv.Atoi(d.Hourly[4].Code)
			day.Icon = Icon(code, false)
		} else {
			day.Icon = "cloud"
		}
		if t, err := time.Parse("2006-01-02", d.Date); err == nil {
			// En español también en el JSON: la shell los traduce sola.
			day.Label = []string{i18n.M("dom"), i18n.M("lun"), i18n.M("mar"), i18n.M("mié"), i18n.M("jue"), i18n.M("vie"), i18n.M("sáb")}[t.Weekday()]
			if d.Date == today {
				day.Label = i18n.M("Hoy")
			}
		}
		r.Days = append(r.Days, day)
	}
	return r
}

// Icon traduce el código de World Weather Online (el que usa wttr.in) a un
// ícono de Material Symbols.
func Icon(code int, night bool) string {
	switch code {
	case 113:
		if night {
			return "clear_night"
		}
		return "sunny"
	case 116:
		if night {
			return "partly_cloudy_night"
		}
		return "partly_cloudy_day"
	case 119, 122:
		return "cloud"
	case 143, 248, 260:
		return "foggy"
	case 200, 386, 389, 392, 395:
		return "thunderstorm"
	case 179, 182, 185, 281, 284, 311, 314, 317, 320, 350, 362, 365, 374, 377:
		return "rainy_snow"
	case 227, 230, 323, 326, 329, 332, 335, 338, 368, 371:
		return "weather_snowy"
	case 176, 263, 266, 293, 296, 299, 302, 305, 308, 353, 356, 359:
		return "rainy"
	}
	return "cloud"
}
