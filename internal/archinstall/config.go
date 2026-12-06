// Package archinstall arma la configuración para instalar Arch Linux con
// archinstall en modo silencioso. El formato sirve de la 4.0 a la 4.5
// (revisado contra el código de las dos).
//
// cactus no particiona ni formatea por su cuenta: archinstall lo hace.
package archinstall

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"

	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/system"
)

// Input es lo que eligió el usuario para la instalación limpia.
type Input struct {
	Disk     system.Disk
	Hostname string
	Username string
	Password string
	Locale   string // es_AR
	Keyboard system.Keyboard
	Timezone string
	Packages []string // paquetes de los repos oficiales
	Kernels  []string // kernels a instalar (nil: linux)
	// PostInstall son comandos de shell que corren dentro del sistema nuevo
	// (como root, en chroot) al terminar.
	PostInstall []string
}

const (
	mib       = 1 << 20
	espStart  = 1    // MiB: alineación estándar
	espSize   = 1024 // MiB
	endMargin = 1    // MiB libres al final para la tabla GPT de respaldo
)

// Subvolúmenes de btrfs. @.snapshots queda listo para snapper, así se puede
// volver atrás antes de cada cambio grande.
var subvolumes = []map[string]string{
	{"name": "@", "mountpoint": "/"},
	{"name": "@home", "mountpoint": "/home"},
	{"name": "@log", "mountpoint": "/var/log"},
	{"name": "@pkg", "mountpoint": "/var/cache/pacman/pkg"},
	{"name": "@.snapshots", "mountpoint": "/.snapshots"},
}

func size(sector int64, unit string, value int64) map[string]any {
	return map[string]any{
		"unit":        unit,
		"value":       value,
		"sector_size": map[string]any{"unit": "B", "value": sector},
	}
}

// NewID genera un UUID v4 para los obj_id de archinstall.
func NewID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// Build devuelve el archivo de configuración y el de credenciales.
// La contraseña va solo en las credenciales, en texto plano: archinstall la
// cifra con yescrypt. Ese archivo se borra apenas termina la instalación.
func Build(in Input, newID func() string) (config, creds []byte, err error) {
	totalMiB := in.Disk.SizeBytes / mib
	rootStart := int64(espStart + espSize)
	rootSize := totalMiB - rootStart - endMargin
	if in.Disk.SizeBytes < system.MinDiskBytes || rootSize <= 0 {
		return nil, nil, i18n.Errorf("el disco %s es demasiado chico", in.Disk.Path)
	}
	sec := in.Disk.SectorSize
	if sec == 0 {
		sec = 512
	}

	partitions := []map[string]any{
		{
			"obj_id":        newID(),
			"status":        "create",
			"type":          "primary",
			"start":         size(sec, "MiB", espStart),
			"size":          size(sec, "MiB", espSize),
			"fs_type":       "fat32",
			"mountpoint":    "/boot",
			"mount_options": []string{},
			"flags":         []string{"boot", "esp"},
			"btrfs":         []any{},
			"dev_path":      nil,
		},
		{
			"obj_id":        newID(),
			"status":        "create",
			"type":          "primary",
			"start":         size(sec, "MiB", rootStart),
			"size":          size(sec, "MiB", rootSize),
			"fs_type":       "btrfs",
			"mountpoint":    nil,
			"mount_options": []string{"compress=zstd"},
			"flags":         []string{},
			"btrfs":         subvolumes,
			"dev_path":      nil,
		},
	}

	cfg := map[string]any{
		"archinstall-language": "English",
		"app_config":           map[string]any{"audio_config": map[string]any{"audio": "pipewire"}},
		"bootloader_config":    map[string]any{"bootloader": "Systemd-boot", "uki": false, "removable": false},
		"disk_config": map[string]any{
			"config_type": "default_layout",
			"device_modifications": []any{map[string]any{
				"device":     in.Disk.Path,
				"wipe":       true,
				"partitions": partitions,
			}},
		},
		"hostname":        in.Hostname,
		"kernels":         kernels(in.Kernels),
		"locale_config":   map[string]any{"kb_layout": in.Keyboard.Console, "sys_lang": in.Locale, "sys_enc": "UTF-8"},
		"network_config":  map[string]any{"type": "nm"},
		"ntp":             true,
		"packages":        in.Packages,
		"profile_config":  map[string]any{"profile": map[string]any{"main": "Minimal"}},
		"swap":            map[string]any{"enabled": true, "algorithm": "zstd"},
		"timezone":        in.Timezone,
		"custom_commands": in.PostInstall,
	}
	// sudo: true pone al usuario en el grupo wheel. polkit toma a wheel como
	// administradores, así pkexec le pide su propia contraseña. root queda
	// sin contraseña (bloqueado).
	cr := map[string]any{
		"users": []any{map[string]any{"username": in.Username, "!password": in.Password, "sudo": true}},
	}
	if config, err = marshal(cfg); err != nil {
		return nil, nil, err
	}
	if creds, err = marshal(cr); err != nil {
		return nil, nil, err
	}
	return config, creds, nil
}

func kernels(k []string) []string {
	if len(k) == 0 {
		return []string{"linux"}
	}
	return k
}

// marshal escribe JSON indentado sin escapar <, > y &, que aparecen en los
// comandos de shell.
func marshal(v any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
