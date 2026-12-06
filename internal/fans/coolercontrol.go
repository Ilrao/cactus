package fans

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/oarpy/cactus/internal/i18n"
)

// DefaultURL es donde escucha coolercontrold si no se cambió su config.
const DefaultURL = "http://localhost:11987"

// DefaultPassword es la contraseña con la que viene CoolerControl hasta
// que el usuario la cambia en su app.
const DefaultPassword = "coolAdmin"

// ErrUnauthorized: el daemon rechazó la contraseña o el token.
var ErrUnauthorized error = unauthorizedError{}

// unauthorizedError traduce el mensaje al mostrarlo (no al arrancar).
type unauthorizedError struct{}

func (unauthorizedError) Error() string { return i18n.T("CoolerControl rechazó el acceso") }

// CoolerControl habla con la API de coolercontrold. Desde la versión 4,
// casi todo pide autenticación: cactus usa un token de acceso propio
// (`Authorization: Bearer cc_...`) guardado en TokenPath.
type CoolerControl struct {
	URL       string
	TokenPath string
	Client    *http.Client
}

// NewCoolerControl apunta al daemon local.
func NewCoolerControl(tokenPath string) *CoolerControl {
	return &CoolerControl{URL: DefaultURL, TokenPath: tokenPath, Client: &http.Client{Timeout: 3 * time.Second}}
}

// Token devuelve el token guardado, o "" si no hay.
func (c *CoolerControl) Token() string {
	b, err := os.ReadFile(c.TokenPath)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// Running dice si el daemon responde (GET /handshake no pide autenticación).
func (c *CoolerControl) Running(ctx context.Context) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL+"/handshake", nil)
	if err != nil {
		return false
	}
	resp, err := c.Client.Do(req)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func (c *CoolerControl) do(ctx context.Context, method, path string, body, out any) error {
	var r *bytes.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		r = bytes.NewReader(b)
	} else {
		r = bytes.NewReader(nil)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.URL+path, r)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if t := c.Token(); t != "" {
		req.Header.Set("Authorization", "Bearer "+t)
	}
	resp, err := c.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return ErrUnauthorized
	}
	if resp.StatusCode/100 != 2 {
		return i18n.Errorf("CoolerControl respondió %s a %s", resp.Status, path)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// Respuestas de la API (solo los campos que usa cactus).
type ccDevices struct {
	Devices []struct {
		UID  string `json:"uid"`
		Name string `json:"name"`
		Type string `json:"type"`
		Info *struct {
			Temps map[string]struct {
				Label string `json:"label"`
			} `json:"temps"`
			Channels map[string]struct {
				Label        *string         `json:"label"`
				SpeedOptions json.RawMessage `json:"speed_options"`
			} `json:"channels"`
		} `json:"info"`
	} `json:"devices"`
}

type ccStatus struct {
	Devices []struct {
		UID           string `json:"uid"`
		StatusHistory []struct {
			Temps []struct {
				Name string  `json:"name"`
				Temp float64 `json:"temp"`
			} `json:"temps"`
			Channels []struct {
				Name string   `json:"name"`
				RPM  *int     `json:"rpm"`
				Duty *float64 `json:"duty"`
			} `json:"channels"`
		} `json:"status_history"`
	} `json:"devices"`
}

type ccModes struct {
	Modes []Mode `json:"modes"`
}

type ccActive struct {
	Current *string `json:"current_mode_uid"`
}

func ccKind(deviceType, label string) Kind {
	l := strings.ToLower(label)
	switch {
	case strings.Contains(l, "liquid") || strings.Contains(l, "coolant") || strings.Contains(l, "water"):
		return KindLiquid
	case deviceType == "CPU":
		return KindCPU
	case deviceType == "GPU":
		return KindGPU
	case strings.Contains(l, "nvme") || strings.Contains(l, "composite"):
		return KindDisk
	}
	return KindOther
}

// Status junta dispositivos, lecturas y modos.
func (c *CoolerControl) Status(ctx context.Context) (Status, error) {
	var devs ccDevices
	if err := c.do(ctx, http.MethodGet, "/devices", nil, &devs); err != nil {
		return Status{}, err
	}
	var stat ccStatus
	if err := c.do(ctx, http.MethodGet, "/status", nil, &stat); err != nil {
		return Status{}, err
	}
	var modes ccModes
	if err := c.do(ctx, http.MethodGet, "/modes", nil, &modes); err != nil {
		return Status{}, err
	}
	var active ccActive
	if err := c.do(ctx, http.MethodGet, "/modes-active", nil, &active); err != nil {
		return Status{}, err
	}

	st := Status{Source: "coolercontrol", Temps: []Temp{}, Fans: []Fan{}, Modes: modes.Modes}
	if st.Modes == nil {
		st.Modes = []Mode{}
	}
	if active.Current != nil {
		st.ActiveMode = *active.Current
	}
	byUID := map[string]int{}
	for i, d := range devs.Devices {
		byUID[d.UID] = i
	}
	for _, s := range stat.Devices {
		i, ok := byUID[s.UID]
		if !ok || len(s.StatusHistory) == 0 {
			continue
		}
		d := devs.Devices[i]
		last := s.StatusHistory[len(s.StatusHistory)-1]
		for _, t := range last.Temps {
			label := t.Name
			if d.Info != nil {
				if info, ok := d.Info.Temps[t.Name]; ok && info.Label != "" {
					label = info.Label
				}
			}
			st.Temps = append(st.Temps, Temp{Device: d.Name, Label: label, Kind: ccKind(d.Type, label), C: t.Temp})
		}
		for _, ch := range last.Channels {
			// Solo ventiladores y bombas: los canales con opciones de velocidad.
			if d.Info == nil {
				continue
			}
			info, ok := d.Info.Channels[ch.Name]
			if !ok || len(info.SpeedOptions) == 0 || string(info.SpeedOptions) == "null" {
				continue
			}
			label := ch.Name
			if info.Label != nil && *info.Label != "" {
				label = *info.Label
			}
			f := Fan{Device: d.Name, Label: label, Duty: -1}
			if ch.RPM != nil {
				f.RPM = *ch.RPM
			}
			if ch.Duty != nil {
				f.Duty = *ch.Duty
			}
			st.Fans = append(st.Fans, f)
		}
	}
	sort.SliceStable(st.Temps, func(i, j int) bool { return kindOrder(st.Temps[i].Kind) < kindOrder(st.Temps[j].Kind) })
	return st, nil
}

func kindOrder(k Kind) int {
	switch k {
	case KindCPU:
		return 0
	case KindGPU:
		return 1
	case KindLiquid:
		return 2
	case KindDisk:
		return 3
	}
	return 4
}

// SetMode activa un modo, buscado por nombre (sin importar mayúsculas) o uid.
func (c *CoolerControl) SetMode(ctx context.Context, nameOrUID string) (Mode, error) {
	var modes ccModes
	if err := c.do(ctx, http.MethodGet, "/modes", nil, &modes); err != nil {
		return Mode{}, err
	}
	for _, m := range modes.Modes {
		if m.UID == nameOrUID || strings.EqualFold(m.Name, nameOrUID) {
			return m, c.do(ctx, http.MethodPost, "/modes-active/"+url.PathEscape(m.UID), nil, nil)
		}
	}
	return Mode{}, i18n.Errorf("no hay un modo %q en CoolerControl", nameOrUID)
}

// Connect entra con la contraseña de CoolerControl, crea un token de acceso
// para cactus y lo guarda en TokenPath (solo legible por el usuario).
func (c *CoolerControl) Connect(ctx context.Context, password string) error {
	jar, _ := cookiejar.New(nil)
	client := *c.Client
	client.Jar = jar

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL+"/login", nil)
	if err != nil {
		return err
	}
	req.SetBasicAuth("CCAdmin", password)
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return ErrUnauthorized
	}
	if resp.StatusCode/100 != 2 {
		return i18n.Errorf("CoolerControl respondió %s al entrar", resp.Status)
	}

	body, _ := json.Marshal(map[string]any{"label": "cactus", "write_access": true})
	req, err = http.NewRequestWithContext(ctx, http.MethodPost, c.URL+"/tokens", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err = client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return i18n.Errorf("CoolerControl respondió %s al crear el token", resp.Status)
	}
	var created struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil || created.Token == "" {
		return i18n.New("CoolerControl no devolvió el token")
	}
	if err := os.MkdirAll(filepath.Dir(c.TokenPath), 0o700); err != nil {
		return err
	}
	return os.WriteFile(c.TokenPath, []byte(created.Token+"\n"), 0o600)
}
