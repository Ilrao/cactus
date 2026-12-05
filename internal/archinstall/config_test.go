package archinstall

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Ilrao/cactus/internal/system"
)

func input() Input {
	kb, _ := system.KeyboardByID("latam")
	return Input{
		Disk:     system.Disk{Path: "/dev/nvme0n1", SizeBytes: 500107862016, SectorSize: 512},
		Hostname: "cactus",
		Username: "ana",
		Password: "secreta123",
		Locale:   "es_AR",
		Keyboard: kb,
		Timezone: "America/Argentina/Buenos_Aires",
		Packages: []string{"niri", "zsh"},
	}
}

func fixedID() func() string {
	n := 0
	return func() string { n++; return strings.Repeat("0", 7) + string(rune('0'+n)) }
}

func TestBuildConfig(t *testing.T) {
	cfg, creds, err := Build(input(), fixedID())
	if err != nil {
		t.Fatal(err)
	}
	var c map[string]any
	if err := json.Unmarshal(cfg, &c); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(cfg), "secreta123") {
		t.Fatal("la contraseña no puede ir en el archivo de configuración")
	}
	// Forma de app_config, que archinstall lee igual de la 4.0 a la 4.5.
	if audio := c["app_config"].(map[string]any)["audio_config"].(map[string]any); audio["audio"] != "pipewire" {
		t.Fatalf("audio: %v", audio)
	}
	if _, old := c["audio_config"]; old {
		t.Fatal("audio_config suelto es la forma vieja")
	}
	loc := c["locale_config"].(map[string]any)
	if loc["kb_layout"] != "la-latin1" || loc["sys_lang"] != "es_AR" {
		t.Fatalf("locale: %v", loc)
	}
	dev := c["disk_config"].(map[string]any)["device_modifications"].([]any)[0].(map[string]any)
	if dev["device"] != "/dev/nvme0n1" || dev["wipe"] != true {
		t.Fatalf("disco: %v", dev)
	}
	parts := dev["partitions"].([]any)
	esp, root := parts[0].(map[string]any), parts[1].(map[string]any)
	if esp["mountpoint"] != "/boot" || esp["fs_type"] != "fat32" {
		t.Fatalf("ESP: %v", esp)
	}
	// 500107862016 B = 476940 MiB; la raíz empieza en 1025 y deja 1 MiB al final.
	rs := root["size"].(map[string]any)
	if rs["value"].(float64) != 476940-1025-1 || rs["unit"] != "MiB" {
		t.Fatalf("raíz: %v", rs)
	}
	if root["fs_type"] != "btrfs" || len(root["btrfs"].([]any)) != 5 {
		t.Fatalf("raíz: %v", root)
	}
	if !strings.Contains(string(creds), `"!password": "secreta123"`) || !strings.Contains(string(creds), `"sudo": true`) {
		t.Fatalf("credenciales:\n%s", creds)
	}
}

func TestBuildRejectsSmallDisk(t *testing.T) {
	in := input()
	in.Disk.SizeBytes = 8e9
	if _, _, err := Build(in, NewID); err == nil {
		t.Fatal("debería rechazar un disco de 8 GB")
	}
}

func TestNewID(t *testing.T) {
	id := NewID()
	if len(id) != 36 || id[14] != '4' {
		t.Fatalf("no es un UUID v4: %s", id)
	}
}

func TestValidators(t *testing.T) {
	for _, ok := range []string{"ana", "juan_perez", "dev-1"} {
		if ValidUsername(ok) != nil {
			t.Errorf("%q debería ser válido", ok)
		}
	}
	for _, bad := range []string{"", "Ana", "1ana", "root", "con espacio"} {
		if ValidUsername(bad) == nil {
			t.Errorf("%q no debería ser válido", bad)
		}
	}
	if ValidHostname("mi-pc") != nil || ValidHostname("-mal") == nil || ValidHostname("con espacio") == nil {
		t.Error("validación de nombre de equipo")
	}
	if ValidPassword("12345") == nil || ValidPassword("123456") != nil {
		t.Error("validación de contraseña")
	}
}
