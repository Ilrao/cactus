package display

import (
	"context"

	kdl "github.com/sblinch/kdl-go"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// edidWithHDR arma un EDID con una extensión CTA que trae el bloque de HDR.
func edidWithHDR(eotf, maxCV byte) []byte {
	e := make([]byte, 256)
	e[126] = 1
	ext := e[128:]
	ext[0], ext[1] = 0x02, 0x03
	// Bloque extendido: etiqueta 7, largo 5: [6, eotf, descriptor, maxCV, avgCV]
	block := []byte{7<<5 | 5, 6, eotf, 0x01, maxCV, 0}
	copy(ext[4:], block)
	ext[2] = byte(4 + len(block))
	return e
}

func TestParseHDR(t *testing.T) {
	h := ParseHDR(edidWithHDR(0x01|0x04|0x08, 96)) // SDR + PQ + HLG; 50·2^3 = 400
	if !h.Supported || strings.Join(h.Formats, ",") != "HDR10,HLG" || h.MaxNits != 400 {
		t.Fatalf("%+v", h)
	}
	if h := ParseHDR(edidWithHDR(0x01, 0)); h.Supported {
		t.Fatal("solo SDR no es HDR")
	}
	if h := ParseHDR(make([]byte, 128)); h.Supported || h.Formats == nil {
		t.Fatalf("sin extensiones: %+v", h)
	}
}

const niriJSON = `{
 "eDP-1": {"name":"eDP-1","make":"BOE","model":"NE160QDM-NY1","physical_size":[340,220],
   "modes":[{"width":2560,"height":1600,"refresh_rate":165000,"is_preferred":true},{"width":2560,"height":1600,"refresh_rate":60002,"is_preferred":false}],
   "current_mode":0,"vrr_supported":true,"vrr_enabled":false,
   "logical":{"x":0,"y":0,"width":1707,"height":1067,"scale":1.5,"transform":"Normal"}%s},
 "DP-1": {"name":"DP-1","make":"Unknown","model":"Unknown","physical_size":null,"modes":[],"current_mode":null,
   "vrr_supported":false,"vrr_enabled":false,"logical":null%s}
}`

func testManager(t *testing.T, json string) (Manager, *[]string) {
	dir := t.TempDir()
	var calls []string
	m := Manager{
		StatePath:  filepath.Join(dir, "cactus", "display.json"),
		KDLPath:    filepath.Join(dir, "niri", "cactus-outputs.kdl"),
		UserConfig: filepath.Join(dir, "niri", "config.kdl"),
		DRMRoot:    filepath.Join(dir, "drm"),
		Niri: func(_ context.Context, args ...string) ([]byte, error) {
			calls = append(calls, strings.Join(args, " "))
			return []byte(json), nil
		},
	}
	edid := filepath.Join(m.DRMRoot, "card1-eDP-1", "edid")
	os.MkdirAll(filepath.Dir(edid), 0o755)
	os.WriteFile(edid, edidWithHDR(0x05, 114), 0o644)
	return m, &calls
}

func TestStatus(t *testing.T) {
	m, _ := testManager(t, strings.Replace(strings.Replace(niriJSON, "%s", `,"max_bpc":10`, 1), "%s", "", 1))
	os.MkdirAll(filepath.Dir(m.UserConfig), 0o755)
	os.WriteFile(m.UserConfig, []byte("// output \"eDP-1\" {\noutput \"DP-1\" {\n    scale 2\n}\ninclude \"cactus.kdl\"\n"), 0o644)

	outs, err := m.Status(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(outs) != 2 || outs[0].Name != "DP-1" || outs[1].Name != "eDP-1" {
		t.Fatalf("%+v", outs)
	}
	dp, edp := outs[0], outs[1]
	if dp.Current != -1 || dp.Title != "DP-1" || !dp.Overridden || dp.BpcSupported || dp.Modes == nil {
		t.Fatalf("DP-1: %+v", dp)
	}
	if edp.CurrentMode != "2560x1600@165.000" || edp.Inches != 15.9 || !edp.BpcSupported || edp.MaxBpc != 10 || edp.Overridden {
		t.Fatalf("eDP-1: %+v", edp)
	}
	if !edp.HDR.Supported || edp.HDR.MaxNits != 591 {
		t.Fatalf("HDR: %+v", edp.HDR)
	}
}

func TestSetSavesAndApplies(t *testing.T) {
	m, calls := testManager(t, strings.ReplaceAll(niriJSON, "%s", ""))
	ctx := context.Background()
	for _, c := range [][2]string{
		{"mode", "2560x1600@60.002"}, {"scale", "1.25"}, {"transform", "90"},
		{"vrr", "on-demand"}, {"position", "-1707,0"},
	} {
		if err := m.Set(ctx, "eDP-1", c[0], c[1]); err != nil {
			t.Fatal(c, err)
		}
	}
	want := "output eDP-1 mode 2560x1600@60.002,output eDP-1 scale 1.25,output eDP-1 transform 90,output eDP-1 vrr on --on-demand,output eDP-1 position set -1707 0"
	if strings.Join(*calls, ",") != want {
		t.Fatalf("llamadas:\n%s", strings.Join(*calls, "\n"))
	}
	out, _ := os.ReadFile(m.KDLPath)
	for _, line := range []string{`output "eDP-1" {`, `mode "2560x1600@60.002"`, "scale 1.25", `transform "90"`, "position x=-1707 y=0", "variable-refresh-rate on-demand=true"} {
		if !strings.Contains(string(out), line) {
			t.Errorf("falta %q en:\n%s", line, out)
		}
	}

	if _, err := kdl.Parse(strings.NewReader(string(out))); err != nil {
		t.Fatalf("KDL inválido: %v\n%s", err, out)
	}

	// Volver a lo automático deja el bloque vacío y se borra.
	for _, c := range [][2]string{{"mode", "auto"}, {"scale", "auto"}, {"transform", "normal"}, {"vrr", "off"}, {"position", "auto"}} {
		m.Set(ctx, "eDP-1", c[0], c[1])
	}
	if kdl, _ := os.ReadFile(m.KDLPath); strings.Contains(string(kdl), "output") {
		t.Fatalf("tendría que quedar sin bloques:\n%s", kdl)
	}

	for _, bad := range [][2]string{{"mode", "rápido"}, {"scale", "9"}, {"transform", "45"}, {"vrr", "si"}, {"bpc", "9"}, {"position", "arriba"}, {"color", "x"}} {
		if err := m.Set(ctx, "eDP-1", bad[0], bad[1]); err == nil {
			t.Errorf("%v tendría que fallar", bad)
		}
	}
}

func TestRefuseLastOutput(t *testing.T) {
	m, calls := testManager(t, strings.ReplaceAll(niriJSON, "%s", ""))
	// DP-1 está apagado: eDP-1 es el único prendido.
	if err := m.Set(context.Background(), "eDP-1", "power", "off"); err == nil {
		t.Fatal("no se puede apagar el único monitor")
	}
	for _, c := range *calls {
		if strings.HasPrefix(c, "output") {
			t.Fatalf("no tenía que tocar nada: %v", *calls)
		}
	}
	if err := m.Set(context.Background(), "DP-1", "power", "off"); err != nil {
		t.Fatal(err)
	}
}
